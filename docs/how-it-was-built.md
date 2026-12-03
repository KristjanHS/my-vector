# How it was built

## Hard debugging: the crash the agent blamed on memory corruption

Plan: [vic-anim SeAssert hunt](plans/archive/2026-11-07-vic-anim-seassert.md) ·
Commits: [52759a3](https://github.com/KristjanHS/my-vector/commit/52759a3) hunt →
[09da0bb](https://github.com/KristjanHS/my-vector/commit/09da0bb) archived, no repro →
[323f20b](https://github.com/KristjanHS/my-vector/commit/323f20b) root cause, plan reopened →
[97812eb](https://github.com/KristjanHS/my-vector/commit/97812eb) fix ·
Review fix: [63bc3aa](https://github.com/KristjanHS/my-vector/commit/63bc3aa) ·
Archive: [2026-11-07-vic-anim-seassert.md](plans/archive/2026-11-07-vic-anim-seassert.md)

### What the agent did

After a firmware ship, the robot's animation process (`vic-anim`) died about 13 seconds
after a restart on an assert inside a closed-source audio library (`se_lib/nrgainv.c:191`), then recovered. I could
have let the smoke test tolerate that one signature; I chose to dig. The agent read the disassembly and the
minidumps and concluded that with a valid gain table and a valid floor the assert could not fire. So either the
table, which sits in writable `.data`, was overwritten at runtime, or a VFP register was corrupted. It wrote a gdb
capture plan around those two branches, with a stopping rule of "stop at the first hit". Ten gdb rounds and five
plain restarts never reproduced the crash, so the plan was archived as "no repro".

### What was wrong

Both branches. When the crash came back, the agent re-read the call site. The library is built
for the soft-float ABI but called the hard-float libc `__isinff` with no bridge between the two. Soft-float passes
the argument in a core register (`r0`); libc reads a VFP register (`s0`), which held the numerator instead of the
ratio. So the infinity check missed `+inf`, the lookup ran past the 18-entry table into relocated pointers, and the
NaN gain tripped the assert. The agent reopened the plan, struck its own hypothesis and the two capture branches,
and wrote the root cause in their place
([323f20b](https://github.com/KristjanHS/my-vector/commit/323f20b)):

```diff
-  ⇒ With a valid table and floor, line 191 **cannot** fail. So either the table memory was overwritten at runtime,
-  or a VFP register value (floor in d8) got corrupted.
+  ⇒ Wrong (19:30): the `isinf` passes the ratio in r0, libc reads s0 = numerator; +inf runs to entry 18 =
+  relocated pointers (NaN) → NaN result. Bin index 0 (11-05, 19:20) and 3 (11:54).
```

```diff
-   - table ≠ file values → **runtime memory corruption** of `.data` → find the writer (watchpoint on the table
-     with the same gdb tooling).
-   - table intact but floor/d8 out of range or NaN → **register/VFP-state corruption**, or the caller passing an
-     unchecked floor (re-read the caller).
```

```diff
+`libsignalessence_softfp.a(nrgainv.o)` is soft-float ABI and calls hard-float libc `__isinff` unbridged (no
+`__se_isinff` in `math_abi_bridge.o`), so it tests the numerator; ratio +inf (bin den = 0) overruns the table.
```

The dumps had no VFP registers, so this was still an inference. A small on-robot repro settled it: built against
the unpatched library it crashed on a `+inf` ratio, and with the fix it returned normally.

### What I decided

The fix was my call, not the agent's. Instead of wrapping the function at link time, I chose to
rename the symbol inside the vendored archive and add a matching wrapper with the right calling convention. While
checking, the agent found a second object in the same library calling `sin` the same broken way; I ruled it gets
the same treatment. I also moved the ship gate from the linked binary to the archive, because a linked binary
keeps an undefined `sin` reference whenever anything calls libm's `sin`, the new wrapper included. The firmware
patch adds the two wrappers to the library's bridge file
([97812eb](https://github.com/KristjanHS/my-vector/commit/97812eb), `robot/firmware/0012-se-isinff-bridge.patch`):

```diff
+@@ -22,3 +22,8 @@ double __attribute__((pcs("aapcs"))) __log10_finite(double x)           { return
+ double __attribute__((pcs("aapcs"))) __log_finite(double x)             { return log(x); }
+ double __attribute__((pcs("aapcs"))) __atan2_finite(double y, double x) { return atan2(y, x); }
+ double __attribute__((pcs("aapcs"))) __fmod_finite(double x, double y)  { return fmod(x, y); }
++
++// my-vector: the two libm calls se_lib made without a bridge (objcopy --redefine-sym in the archive).
++// nrgainv.o's isinf test on the gain-table ratio; glibc __isinff reads s0, so +inf ran off the table (nrgainv.c:191).
++int __attribute__((pcs("aapcs"))) __se_isinff(float x)              { return isinf(x) ? (x > 0 ? 1 : -1) : 0; }
++double __attribute__((pcs("aapcs"))) __se_sin(double x)             { return sin(x); }
```

### Review fix

The fix also added a static check (S6) that fails the build when the archive calls a libm
function without a bridge. The review found that S6 matched function names with a hand-written regex, which missed
the `__*_finite` variants, the `l` suffix, `fmax`/`copysign` and weak references. The check now takes its list
from the SDK's own libm exports plus libc's float classifiers, and it is red on the unpatched archive (`nrgainv.o:
__isinff`, `policy_actions.o: sin`) and green with the patch
([63bc3aa](https://github.com/KristjanHS/my-vector/commit/63bc3aa), `robot/firmware/check-static.sh`):

```diff
@@ -113,16 +113,33 @@ echo "src markers OK ($n)"
 
 # S6: the soft-float se_lib archive calls hard-float libm only through math_abi_bridge.o's pcs("aapcs") wrappers
 # (a direct call passes floats in core registers; libm reads VFP ones: the vic-anim nrgainv.c:191 SeAssert).
+# Float functions = the SDK's libm exports + libc's float classifiers (glibc keeps __isinff & co. in libc).
+# Flagged: an undefined ref (U or w) to one of them, outside the bridge, that no archive member defines itself.
 se_a=3rd/signalEssence/v009/vicos-highres/platform/anki_victor_example/build/libsignalessence_softfp.a
-math_re='(a?sin|a?cos|a?tan|atan2|sinh|cosh|tanh|sincos|exp|exp2|expm1|log|log2|log10|log1p|pow|sqrt|cbrt|hypot|ceil|floor|round|lround|trunc|rint|lrint|fmod|fabs|ldexp|frexp|modf|__isinf|__isnan|__finite|__fpclassify|__signbit)f?'
```

```diff
+  float_fns=$({ dyn "$sysroot/libm.so.6"
+    dyn "$sysroot/libc.so.6" | grep -E '^(__)?(isinf|isnan|finite|frexp|ldexp|modf|scalbn|copysign|signbit|fpclassify)[fl]?$' || true
+  } | sort -u)
+  grep -qx sin <<<"$float_fns" && grep -qx __isinff <<<"$float_fns" || die "S6: cannot read the SDK libm/libc exports (the check would pass vacuously)"
```

The same commit trimmed the plan to its rulings and archived it.

## Design rejected: the agent's winning opener credited the wrong source

Plan: [search news quality](plans/archive/2026-11-11-search-news-quality.md) ·
Commits: [0c5b2d0](https://github.com/KristjanHS/my-vector/commit/0c5b2d0) opener + replay arms →
[e187702](https://github.com/KristjanHS/my-vector/commit/e187702) news-ask timeout and fallback (ruling Q16) ·
Review fixes: [79ce09b](https://github.com/KristjanHS/my-vector/commit/79ce09b),
[ba580f9](https://github.com/KristjanHS/my-vector/commit/ba580f9) ·
Archive: [2026-11-11-search-news-quality.md](plans/archive/2026-11-11-search-news-quality.md)

### What the agent did

On Estonian news questions, the local model sometimes said it could not search, even
with fresh results in its prompt. The agent's fix was to prefill the first words of the reply. Its first replay
compared a source-naming opener (`<first host> andmetel`, "according to (source)") with a generic one
("Otsingu järgi", "according to the search"), eight runs each. By the decision rule set for that replay, the
source arm won: no refusals and no markdown lists. The agent noted one known cost and moved on to building it: on
a question whose answer drew on several outlets, the replies credited items from other outlets to the
first one.

### What I decided

A news answer that credits the wrong outlet is not acceptable, however well it does on
refusals. Before anything was built, I asked for a second replay with two new arms: one that credits every source
("ERRi, Reutersi ja Äripäeva andmetel", "according to ERR, Reuters and Äripäev") and a sentence-shaped generic one
("Värskete uudiste järgi", "according to the latest news"). Among the arms that rarely refused, the new rule
ranked by wrong credit plus made-up facts first, then by lists. Wrong credit and made-up facts were judged by hand
against the search results; each cell counts replies out of eight (from the plan):

| arm | strict | lists | wrong credit | made-up | wc+mf | names source |
|---|---|---|---|---|---|---|
| source | 0 | 0 | 5 | 2 | 7 | 8 |
| generic "Otsingu järgi" | 0 | 6 | 1 | 2 | 3 | 5 |
| allsrc "ERRi, Reutersi ja Äripäeva andmetel" | 0 | 1 | 1 | 3 | 4 | 8 |
| sentgen "Värskete uudiste järgi" | 0 | 0 | 0 | 2 | 2 | 0 |

The sentence-shaped opener won: 2, against 3 for the generic and 4 for all sources. The agent flagged that the
margin is fragile (one hand call flips it) and that this opener never names a source. Crediting every source needs
a rule for Estonian genitive forms of host names, and the simple one got half of the hosts wrong, which counted
against the all-sources arm as well. The opener that
shipped ([0c5b2d0](https://github.com/KristjanHS/my-vector/commit/0c5b2d0),
`chipper/pkg/wirepod/ttr/fork_prefill.go`):

```diff
+// forkNewsOpener is the OllamaEt reply's prefilled opener on a news ask with web results (search-news-quality Q9/Q10).
+const forkNewsOpener = "Värskete uudiste järgi"
+
+// forkPrefill holds esn's opener for its ask, set by forkAIReq after the search and taken by forkLLMStream.
+var forkPrefill sync.Map // esn -> forkCannedReply{ask, opener}
+
+// forkPrefillSet gives an OllamaEt news ask with a web block (not Unavailable) its opener; any other ask clears esn's.
+func forkPrefillSet(esn, last, l, brain, block string, prev []string) {
+	if brain == prompt.OllamaEt && block != "" && block != search.Unavailable(l) && search.NewsAsk(last, prev, l) {
+		forkPrefill.Store(esn, forkCannedReply{last, forkNewsOpener})
+		return
+	}
+	forkPrefill.Delete(esn)
+}
```

### Review fixes

The first review
([79ce09b](https://github.com/KristjanHS/my-vector/commit/79ce09b)) found that the search benchmark's query-rewrite arms
(a separate measurement in 0c5b2d0, not the opener replay arms above) skipped the relevance gate production runs, so they scored results the robot would have thrown away; the arms now
score what the gate keeps. The second review
([ba580f9](https://github.com/KristjanHS/my-vector/commit/ba580f9)), after news asks got a longer search deadline
and a keyword fallback, fixed a data race in a test, restored the check that every news query carries the topic,
and pinned the news provider to a single call in the fallback test. It also found a gap in the opener itself: when
the news provider is late and only undated fallback hits arrive, the reply still opens with "according to the latest news". That went to the
backlog as an open item rather than into a quick patch, and the plan was archived in the same commit.

## Agent bug caught: a removed memory fact could still reach the model

Plan: [memory M2](plans/archive/2026-11-08-memory-m2.md) ·
Commits: [9d59701](https://github.com/KristjanHS/my-vector/commit/9d59701) …
[01dddbd](https://github.com/KristjanHS/my-vector/commit/01dddbd) build stages →
[f6cdbd4](https://github.com/KristjanHS/my-vector/commit/f6cdbd4) review findings into the plan ·
Review fixes: [a68b590](https://github.com/KristjanHS/my-vector/commit/a68b590),
[2f8db93](https://github.com/KristjanHS/my-vector/commit/2f8db93) ·
Archive: [2026-11-08-memory-m2.md](plans/archive/2026-11-08-memory-m2.md)
([28f8211](https://github.com/KristjanHS/my-vector/commit/28f8211))

### What the agent did

The robot got a long-term memory. Chat turns are captured as they happen; a nightly pass
pulls candidate facts out of finished sessions, merges them with the facts it already holds, rebuilds a short
profile, and runs a guard: ten fixed questions answered before and after the merge, and if an answer is lost the
pass reverts. A Memory card on the settings page lists the facts and lets me remove one. The agent built this in
stages, each with its own tests, and every stage was green.

### What was wrong

A review by a separate reviewer agent over the whole stage range found what the stage tests
could not: the pass works from a snapshot (`pre`) read at its start, and the model calls take a while. A fact I
removed on the card during a pass was still in that snapshot, so it was sent to the model in the later merge
batches and in the guard's baseline, and a guard revert could put back a profile built from it. A second finding
was about time zones: pruning of already-extracted sessions used the wrong day boundary, so a session after
midnight in the robot's zone could be extracted twice. The findings went into the plan as two new rulings (M26:
a fact removed mid-pass never reaches a model or a profile; M27: the prune boundary) and a fix stage. The first fix
re-reads the removals before every merge batch and before the guard
([a68b590](https://github.com/KristjanHS/my-vector/commit/a68b590), `chipper/pkg/myvector/memory/run.go`):

```diff
@@ -82,7 +82,14 @@ func runESN(ctx context.Context, t llm.Target, esn string, zone *time.Location)
 		return err
 	}
 	changed := false
-	for _, b := range pre.Batches(esn) {
+	for _, c := range Categories {
+		if err := pre.DropRemoved(esn); err != nil {
+			return err
+		}
+		b := pre.Batch(esn, c)
+		if len(b.Cands) == 0 {
+			continue
+		}
 		ops, err := Merge(ctx, t, b)
```

```diff
 	guard := "-"
+	if err := pre.DropRemoved(esn); err != nil {
+		return err
+	}
```

### Review fix

The fix got its own review, and it found the same hole one level down: the guard asks its ten
questions one call at a time, so a removal that lands between two of them still reached the model, and the
removal alone could make an answer disappear and trigger a revert. Now every guard call syncs the removals first,
and when an answer is lost after a removal, only those questions are asked again against the synced baseline
before anything reverts. The same commit stopped a failed model call from counting as a merge try
([2f8db93](https://github.com/KristjanHS/my-vector/commit/2f8db93), `chipper/pkg/myvector/memory/run.go`):

```diff
+	gone := removedN(pre, esn)
 	before, err := Answers(ctx, t, pre, esn)
 	var after map[string]bool
 	if err == nil {
 		after, err = Answers(ctx, t, mid, esn)
 	}
 	lost := Lost(before, after)
+	if err == nil && len(lost) > 0 {
+		if err = pre.DropRemoved(esn); err == nil && removedN(pre, esn) > gone {
+			var again map[string]bool
+			if again, err = answers(ctx, t, pre, esn, lost); err == nil {
+				for _, c := range lost {
+					before[c] = again[c]
+				}
+				lost = Lost(before, after)
+			}
+		}
+	}
```

Each fix commit lists its red demos: the guarding line mutated, the test failing with the message it prints, the
line restored. The plan was archived with the next batch of work.

## Agent debt deleted: the one-off vision helper the setting replaced

Plan: [vision setting](plans/archive/2026-11-08-vision-setting.md) ·
Commits: [fba3499](https://github.com/KristjanHS/my-vector/commit/fba3499) `VisionModel` deleted, camera
target resolved like the brain's ·
Review fix: [516c1b1](https://github.com/KristjanHS/my-vector/commit/516c1b1) ·
Archive: [2026-11-08-vision-setting.md](plans/archive/2026-11-08-vision-setting.md)
([7829a54](https://github.com/KristjanHS/my-vector/commit/7829a54))

### What the agent did

When Estonian mode arrived, a photo question asked in Estonian needed a different local
model than the Estonian chat model. The agent solved it with a small helper, `llm.VisionModel`, that returned a
model name for that one case, plus model swapping and unloading inline in the camera request. It worked, and it
was the kind of code that stays forever: a special case keyed on one language, returning a bare string where every
other path resolved a full target (provider, address, model).

### What I decided

When the camera got its own per-language setting, I ruled `VisionModel` deleted (V3) rather
than keeping the special case beside the new setting. The first stage was a behaviour-preserving refactor:
the camera now resolves a full target the same way the brain does, and the request swaps its client to it
([fba3499](https://github.com/KristjanHS/my-vector/commit/fba3499), `chipper/pkg/myvector/llm/llm.go`):

```diff
@@ -175,12 +175,18 @@ func ResolveOllama(c Config, l string, kg KG, model string) (Target, bool) {
 	return Target{Ollama, u + "/v1", "ollama", model}, true
 }
 
-// VisionModel is the Ollama model an et-EE photo question uses (E26): the en-US one when that is Ollama.
-func VisionModel(c Config, kg KG) string {
+// ResolveVision is language l's camera Target: Resolve's, but et-EE on Ollama asks (same base) the en-US Ollama
+// model, else DefaultENModel (E26); false leaves the photo question on wire-pod's Knowledge.
+func ResolveVision(c Config, l string, kg KG) (Target, bool) {
+	t, ok := Resolve(c, l, kg)
+	if !ok || !t.Ollama() || l != lang.Estonian {
+		return t, ok
+	}
+	t.Model = DefaultENModel
 	if p, _ := Effective(c, kg); p[lang.English].Provider == Ollama && p[lang.English].Model != "" {
-		return p[lang.English].Model
+		t.Model = p[lang.English].Model
 	}
-	return DefaultENModel
+	return t, true
 }
```

An earlier review the same day had already deleted another leftover of the same kind: `forkTopP`, a per-model
`top_p` patch that a new per-model sampling table had made dead
([fd28127](https://github.com/KristjanHS/my-vector/commit/fd28127)).

### Review fix

The review found that the refactor had copied one problem into the new code. The camera path read
"is a robot listening right now?" a second time, separately from the brain's read, so if listening changed in
between, the request, its reply cap, the model unloads and the client could each follow a different target. And a
failed vision resolve would have produced a client with an empty address. The fix derives the camera target from
the brain target that was already resolved, so one read decides both, and falls back to the brain with a log line
([516c1b1](https://github.com/KristjanHS/my-vector/commit/516c1b1), `chipper/pkg/wirepod/ttr/fork_prompt.go`):

```diff
-	v, _ := forkResolveVision(c, l, kg)
+	v, vok := forkVision(c, l, kg, t)
+	if !vok {
+		logger.Println("myvector llm: camera " + l + " has no vision target — asking the brain " + t.Model)
+		v = t
+	}
```

```diff
-// forkResolveVision is llm.ResolveVision; while any robot listens l's brain is listen.Model on Ollama, as in
-// forkResolve (a copied profile map: the saved one is untouched).
-func forkResolveVision(c llm.Config, l string, kg llm.KG) (llm.Target, bool) {
-	if forkListening.Any(time.Now()) {
-		ps := map[string]llm.Profile{l: {Provider: llm.Ollama, Model: listen.Model}}
-		for k, p := range c.Profiles {
-			if k != l {
-				ps[k] = p
-			}
+// forkVision is llm.ResolveVision on the already-resolved brain t (one listening read decides both): et-EE on Ollama
+// keeps t's base and takes the vision model; false = no vision target (a copied profile map: the saved one is untouched).
+func forkVision(c llm.Config, l string, kg llm.KG, t llm.Target) (llm.Target, bool) {
+	if !t.Ollama() || l != lang.Estonian {
+		return t, true
+	}
```

The rest of the plan (the setting itself, a local vision benchmark, the settings page) built on that target.

## Upstream merge: wire-pod's new token field left Ollama replies uncapped

Upstream: [wire-pod #521](https://github.com/kercre123/wire-pod/pull/521), merge
[5462556](https://github.com/KristjanHS/my-vector/commit/5462556) ·
Plan: [prompt templates](plans/archive/2026-11-07-prompt-templates.md) ·
Commits: [d8d5741](https://github.com/KristjanHS/my-vector/commit/d8d5741) reply cap on upstream's field →
[c3d47cd](https://github.com/KristjanHS/my-vector/commit/c3d47cd) Ollama capped with `max_tokens` ·
Review fix: [cd12589](https://github.com/KristjanHS/my-vector/commit/cd12589) ·
Archive: [2026-11-07-prompt-templates.md](plans/archive/2026-11-07-prompt-templates.md)
([424800e](https://github.com/KristjanHS/my-vector/commit/424800e))

### What came upstream

In August 2026 wire-pod merged #521 from Tomas Kafka. Both of its LLM requests, the spoken answer built in
`CreateAIReq` and the camera question in `DoGetImage`, moved their 2048-token cap from `MaxTokens` to
`MaxCompletionTokens`: GPT-5 era models reject `max_tokens`, and go-openai refuses to send it at all for `gpt-5`,
`o1`, `o3` and `o4` model names
([a54a1d0](https://github.com/KristjanHS/my-vector/commit/a54a1d0), `chipper/pkg/wirepod/ttr/kgsim.go`):

```diff
 	aireq := openai.ChatCompletionRequest{
-		Model:            model,
-		MaxTokens:        2048,
+		Model:               model,
+		MaxCompletionTokens: 2048,
```

my-vector branched from wire-pod on 2026-11-02 at #538
([2105e86](https://github.com/KristjanHS/my-vector/commit/2105e86)), so #521 was already in the base. There was no
conflict to resolve, but every fork request built on upstream's struct inherited the new field. The fork keeps those
two upstream lines unchanged and sets its own cap afterwards, in `forkAIReq` and `forkCameraReq`.

### What the fork had to check

The prompt-templates plan gave each brain its own reply cap. Stage 1 set it on the field upstream had just chosen,
`r.MaxCompletionTokens = prompt.ReplyCap(brain)`: 400 tokens for Claude, 300 for Ollama
([d8d5741](https://github.com/KristjanHS/my-vector/commit/d8d5741)). The unit tests read the same field back, so
they passed. Stage 4's end-to-end check did not: a "2000-word dragon story" asked on Ollama ran about 400 words and
ended on its own instead of being cut. A direct probe of Ollama 0.40.14's `/v1/chat/completions`, a 500-word story
ask with a cap of 40, showed why (from the commit message):

```
max_completion_tokens=40 -> completion_tokens 632, finish_reason stop    (ignored)
max_tokens=40            -> completion_tokens 40,  finish_reason length  (honoured)
```

Ollama's OpenAI-compatible endpoint ignored the field upstream had moved to. The fix keeps upstream's field for
Claude and sends `max_tokens` to an Ollama target, on the spoken answer and on the camera follow-up
([c3d47cd](https://github.com/KristjanHS/my-vector/commit/c3d47cd), `chipper/pkg/wirepod/ttr/fork_prompt.go`):

```diff
-	r.MaxCompletionTokens = prompt.ReplyCap(brain)
+	forkReplyCap(&r, ollama)
```

```diff
+// forkReplyCap sets the brain's ReplyCap: Ollama's /v1 honours only max_tokens (0.40.14 ignores max_completion_tokens).
+func forkReplyCap(r *openai.ChatCompletionRequest, ollama bool) {
+	n := prompt.ReplyCap(forkBrain(ollama))
+	if ollama {
+		r.MaxTokens, r.MaxCompletionTokens = n, 0
+	} else {
+		r.MaxTokens, r.MaxCompletionTokens = 0, n
+	}
+}
```

After the fix the same story ask on Ollama stopped at 248 words, cut mid-sentence. The test now checks both fields,
so a cap sent in the wrong field fails: with the Ollama branch put back to `max_completion_tokens`, it failed with
`max_tokens, max_completion_tokens = [0 300], want [300 0]`.

### Review fix

The review of the stage range found two more requests built the same way: the Test button of the LLM picker
(`ping` in `chipper/pkg/myvector/llm/http.go`) and `scripts/llm.sh ping`. Both now send `max_tokens` to Ollama
([cd12589](https://github.com/KristjanHS/my-vector/commit/cd12589), `chipper/pkg/myvector/llm/http.go`):

```diff
-	if t.Ollama() {
-		req.ReasoningEffort = "none"
+	if t.Ollama() { // Ollama's /v1 ignores max_completion_tokens
+		req.ReasoningEffort, req.MaxTokens, req.MaxCompletionTokens = "none", 32, 0
 	}
```

`TestLLMTestHandler` reads the body the fake server received: `max_tokens` only for Ollama, `max_completion_tokens`
only for Claude. Its red demos, the Ollama swap removed and a Claude ping with `MaxTokens`, failed with "want
max_tokens only" and "want max_completion_tokens only". The Claude side kept upstream's field, with one more
adjustment the same day: Claude thinks inside `max_completion_tokens`, so a 32-token Test ping could come back
empty, and the cap went to 256 ([88dc9e5](https://github.com/KristjanHS/my-vector/commit/88dc9e5)).

### Verification

`make check` runs the guarding tests on every change: `TestForkPromptReplyCap`,
`TestForkPromptReplyCapLongAsk` and `TestForkPromptReplyCapProfile` (`go test -run Fork ./pkg/wirepod/ttr/`) and
`TestLLMTestHandler` (`go test ./pkg/myvector/...`). Upstream's two `MaxCompletionTokens: 2048` lines are still
untouched in `kgsim.go` and `kgsim_cmds.go`, so a later wire-pod change to them meets no fork edit on those lines;
`forkAIReq` and `forkCameraReq` set the fork's cap after upstream has built the request.

---

The working method behind these trails (plans with rulings, a fresh reviewer agent after each change, red demos
before a test counts) is written up in [claudeconf](https://github.com/KristjanHS/claudeconf).
