# et brain replay: root causes and fixes

**Status**: ⏳ Stage 4 next. R0 shipped (`search.NotFound`); R1, R2, R4, R5, R6 committed. Replies and logs: `robot/work/haiku-et/` (`*.jsonl` Haiku,
`*-estllm.jsonl` + `.log` local model with search lines and prompts).

Replay: `cd chipper && DEBUG_LOGGING=true DEBUG_PRINT_PROMPT=true go run ./pkg/myvector/chainprobe -chain ../robot/work/haiku-et/<set>.json [-chained] -search -arms 0,E -brain claude:claude-haiku-5-5`

| id | symptom (replayed 2026-12-05) | root cause | fix · edit site | falsifier |
|---|---|---|---|---|
| R1 | "räägi esimesest lähemalt." after a news turn: no lookup; Haiku once "ma ei saa internetist otsida", local model invents | verified: `search.Route` → none (no cue word), so no block; `pointer`/`numeral` lack the ordinal case forms | a cue-less ask with a tell or "more" word and a pointer or from-ordinal ("esimesest", "the first") takes the class and topic of its newest Live/Recent earlier ask, never Weather, within the 2 asks `forkPrevAsks` keeps · `search.Fill`, `forkSearching`, `NewsAsk`, `followQuery`, `numeral` | `TestFillFollowUp`: that ask after `incident` sends one query with the topic; "aitäh." after it sends none |
| R2 | off-topic hits in the block: Äripäev "Viimsi luksusarendus" for kiibitootjate + finantsturge, tele2.ee for "mobiiliga ei saa valida", a rimi.ee cleaning tip for "kas Rimi on praegu lahti", a fintech story for "tiibi tootjate" | measured: hits kept on a generic word ("mõjutavad", "eestis", "saa"); the tele2 and Rimi hits match a real ask word | ruled: generic words count only when the ask has no other topic word · `search.genericWord`, `topicWords` | `TestRelevant`; `searchbench -news -providers tavily -arms N1+N3` relevance ≥ 2.0 |
| R3 | local model, chained: rep 1 answers turns 3–7 inside parentheses; rep 2 answers "aitäh." and "semikond…" with the INTRAC story | hypothesis: it copies its own earlier reply from the remembered chat (prefilled turns already drop it, `forkPrefillFor`) | ruled: keep the remembered chat; not seen after R4 (`r3-estllm.jsonl`, 2 reps) · — | `chain.json -chained -arms E`: turns 3–7 answer their own ask |
| R4 | local model opens with the source form: "(cnbc. com, 30.11) …", "Majandus. postimees. ee, 1.12.26 …" (4 of 18 prefilled replies) | replayed: it copies the "(allikas, kuupäev)" form from the opener and the block lines | block lines "allikas, kuupäev: tekst" and an opener without parentheses on `ollama-et` · `search.render`, `prompt.SearchWrap` | news + misheard sets, arm E: 0 replies open with "(" |
| R5 | local model on table-shaped hits: PM ask → "ei õnnestunud leida" / "Kaja Kallas"; euro ask → "1,085 … 85 senti" | hypothesis: `clip` keeps the page head (table markup), the answer sits past the cut; Haiku's longer snippets hold it | ruled: cut the snippet around the first query-word match, both brains · `search.clip`, `render`, `Block` | `TestClipAt`; `r5.json` arm E turn 2 gives the block's rate |
| R11 | local model, "kes on Eesti peaminister?": "Lauri Läänemets" after R5 | replayed: its 3 hits hold no PM name (an err.ee headline quotes Läänemets); Haiku reads "Kristen Michal" from hit 4 | ruled: leave; 5 hits named Michal 0 of 3 (`r11-five.jsonl`) · — | `r5.json` arm E turn 1 names Michal |
| R12 | "otsi Eesti rahvaarv", "mis toimub täna Eestis?": every English hit dropped, reply NotFound | review probe: the only non-generic word is a verb or untranslated noun, so "estonia" no longer counts | ruled: "toimu…" is a cue word and "rahvaarv" translates to "population"; no retry with generic words (it brings the R2 hits back) · `search.cueWord`, `lexicon` | `TestRelevant` rows "toimub is a cue, so eestis counts", "a translated noun matches the English hit" |
| R6 | local model, "mis kell on Tokyos?": "umbes 2 tundi ees", "kuuskümmend kuus tundi" (Haiku 3 of 3 right) | verified: no lookup, the model computes from the prompt's Tallinn time | ruled: canned reply from Go time zones for a fixed ~25-city table (unlisted place → the model), worded "Tokyos on kell 17:58, seitse tundi meist ees." · `forkClockReply`, `forkCannedSet` | `TestForkCannedClock` |
| R7 | local model news replies run 4–6 sentences; 2 of 40 hit the cap mid-sentence | not investigated | — · `prompt.ReplyCap`, `prompt.SearchWrap` | — |
| R8 | "otsin kuiduseid …" (said: "otsi uudiseid") runs no search | STT mis-hearing; `otsin` is no command by design | `backlog.md` (docs/) mic-capture and STT-hotwords lines | — |
| R9 | Haiku: 5 of 40 replies with an Estonian slip (in the raw model output); mis-heard "semikondaktor" kept as a word in 5 of 6 | model behaviour; a Claude prompt line is the only lever | [USER DECISION] `backlog.md` (docs/) §OWED[USER] "Haiku as the et brain" | — |
| R10 | Haiku, "otsi." right after a news reply: asks back or promises to search | verified: the lookup ran on the same topic and returned the same hits; the ask names nothing new | ruled not a defect | — |

## Stages

1. R1 — code + tests, then replay `chain.json -chained` turn 3 on both brains.
2. R2 — matched-word log line (`search kept`), `searchbench -news -gate/-show/-asks`, the ruled gate.
3. R4, R5, R6 — one commit each, each replayed on arm E.
4. R12, R9 [USER DECISION] rounds (R3, R11 ruled); R7 only if still seen after R4 (no local news replay since R4).
5. `make check`, code review of the range, archive.
