# Backlog

## OWED[USER]

### Live checks

- README face photo (`2026-12-04-readme-face-photo.md (docs/plans/)` Stages 4–5): at the robot, Claude fires a silent `fork_caption` → readable at ~40 cm (õ š ž)?; ask one ET question (sound: quiet status ≠ 3, then `robot/quiet/scan.sh '<t>'` exits 0) → caption stays up through an answer > 4 s. The README photo is done (2026-12-13).
- connman ignores tailscale0 live (`2026-12-05-connman-ignore-tailscale0.md (docs/plans/archive/)` row 3): robot on the home LAN, after `make ship`, over LAN ssh `systemctl restart connman; sleep 5; ip -o -4 addr show tailscale0 | grep -q inet`, then `robot/tailscale/doctor.sh` exits 0; fails → `doctor.sh --heal`, keep its `was:` line.
- Voice stream split live listen (`2026-11-12-ai-debt-sweep.md (docs/plans/)` Stage 4.1): `make ship`, quiet status ≠ 3, ask before sound; one PC-voice answer plays whole, no cut or stutter, and "hey vector" mid-answer stops it; `robot/quiet/scan.sh '<t>'` exits 0.
- Shared page CSS eyeball (`2026-11-12-ai-debt-sweep.md (docs/plans/)` Stage 3.3): after `make ship`, open `/myvector/voice`, `/myvector/prompt`, `/myvector/wifi` in light and dark — colours, buttons, cards and the sticky top bar look as before.
- Web login voice turn live (`2026-11-11-webui-auth.md (docs/plans/)` Stage 5 row 7): quiet status ≠ 3, ask before sound; "Hey Vector, what time is it?" → robot answers; `robot/quiet/scan.sh '<t>'` exits 0
- Search news live (`archive/2026-11-11-search-news-quality.md` (docs/plans/) Q16): `make ship`, quiet ≠ 3, ask before sound; et "otsi uudiseid Nvidia aktsia kohta" → `journalctl -u wire-pod --since '<t>' | grep 'myvector: search'` shows `tavily ok` < 5000 ms; `robot/quiet/scan.sh '<t>'`.
- Search trigger live (`archive/2026-11-11-search-trigger-fixes.md` (docs/plans/)): `make ship`, quiet ≠ 3, ask before sound; in et mode en "search for news about semiconductors", then "otsi seda" → `journalctl -u wire-pod --since '<t>' | grep -c 'myvector: search topic'` ≥ 1, no 10 s timeout; `robot/quiet/scan.sh '<t>'`.
- Camera et relay live (`2026-11-10-camera-et-relay.md` (docs/plans/archive/) 3.1): `make ship`, quiet status ≠ 3, ask before sound; et "mida sa näed?" + "mis värvi mu särk on?" → Estonian answer to each, ~5 s; `journalctl -u wire-pod --since '<t>' | grep -c 'camera relay '` ≥ 1; `robot/quiet/scan.sh '<t>'`.
- Vision phrase trigger live (`archive/2026-11-08-vision-setting.md` (docs/plans/) 5.2): `make ship`, quiet status ≠ 3, ask before sound; et "mida sa näed?" + en "what do you see?" → robot says "Vaatan." / "Let me look." then describes; `journalctl -u wire-pod --since '<t>' | grep -c 'myvector vision: phrase ask'` = 2; `robot/quiet/scan.sh '<t>'`. Pass also closes camera-et-relay 3.1.
- Photo follow-up live (`2026-11-10-photo-followup.md` (docs/plans/archive/) Live row): `make ship`, quiet ≠ 3, ask before sound; "mida sa näed", then while he listens "kus pildi peal asub rulli keeratud joogamatt?" → no countdown, says left; then "tee uus pilt" → countdown.
- Native photo follow-up live (`2026-11-10-native-photo-followup.md` (docs/plans/archive/) Live line): `make ship`, quiet ≠ 3, ask before sound; "hey vector, pildista" → photo; "hey vector, mis pildi peal on?" → no countdown, describes it; "hey vector, tee pilt" → countdown + describe.
- Silent wake gate live (`2026-11-10-silent-wake-gate.md` (docs/plans/archive/) S1): set wake sensitivity 0.75 in the wire-pod UI, `make ship`; next false wake → `journalctl -u wire-pod | grep 'silent wake'` hits, robot silent; a real request still answered.
- Silent wait live (`archive/2026-11-10-silent-wait-visuals.md` (docs/plans/) 2b, 3, 4): ship firmware `0022` + `make ship`; quiet ≠ 3, ask before sound; `anim.sh` kg searching −99; a KG, a wake-word and a photo turn each show a wait face with 0 s above −45 dBFS until the answer (W8; follow-up still arms); `robot/quiet/scan.sh '<t>'`.
- Ollama et split (`2026-11-10-ollama-et-prompt.md` (docs/plans/archive/)): `make ship`; `/myvector/prompt` Ollama et tab shows only the "About me (eesti)" box; in et ask Vector to sing — the persona dropped `SingEt`, a refusal re-opens it.
- Follow-up listening live (`2026-11-07-follow-up-listening.md` (docs/plans/archive/) 6.1, 7.3): `make ship`, restart wire-pod; "ask me a riddle" → answer → chain, "dance" mid-chain goes to the LLM, et once; silent P4 rerun: no "Ready", no answered turn (`journalctl -u wire-pod | grep follow-up`).
- Follow-up "jah" by voice (`2026-11-07-follow-up-listening.md` (docs/plans/archive/) 7.5, after 7.3's ship): `mkdir robot/work/et-stt/mic` (capture is on only while it exists), answer a follow-up with "jah", then `robot/work/et-stt/venv/bin/python et-stt/nospeech.py --max 0.6 <newest robot/work/et-stt/mic/*.ogg>` must exit 0.
- SDK audio orphan live (`2026-11-09-sdk-audio-orphan.md` (docs/plans/archive/)): `make ship` (patch 0019 + vic-cloud gateway), then `voiceprobe overlap` — B refused (ResourceExhausted), A/C/D/F hear PlaybackComplete, no `starved` / `VERIFY(_audioPrepared)` line.
- Answer conn + prepare race live (`2026-11-09-answer-conn-and-prepare-race.md` (docs/plans/archive/)): `make ship` (patch 0021), then `voiceprobe race` PASS, a touch mid-answer cuts the sentence, wire-pod :443 conns (`ss`) flat after 5 answers.
- WiFi baseline live (`2026-11-07-wifi-baseline-hardening.md` (docs/plans/archive/) 6.1): rows 1–3 + route PASS; left: `scripts/live-check.sh stt` (saved lang en-US first) and row 5 `make ship`.
- WiFi baseline keys + leftovers (same plan, 1.2/2.1): `make server-pin` nft 8084 check; live `robot/diskguard/apply.sh`.
- LLM picker page by eye (`2026-11-06-llm-picker-page.md` (docs/plans/archive/) Stage 5 §2 items 3+5): Ollama-down warning, cleared key → Claude disabled + 400, upstream Knowledge save keeps the fork profile.
- Prompt templates by ear + eye (`2026-11-07-prompt-templates.md` (docs/plans/archive/) OW): et-EE weekday + number-heavy ask on the robot (persona, digits only for times), `/myvector/prompt` page.
- Voice listening: `2026-11-05-vector-voice-verify.md` (docs/plans/archive/) V5 rows 3–5 (interrupt, sentence gaps, KG Acapela).
- Reply cap live (`2026-11-07-reply-cap-by-ask.md` (docs/plans/archive/) 2.1–2.2): after `make ship` + wire-pod restart, `fakebot -say "tell me a story about a robot"` → `journalctl -u wire-pod | grep 'reply cap'` shows the long cap; story audible on Vector.
- Web search by ear (`2026-11-07-web-search.md` (docs/plans/archive/) 1.5 + 6.1, volume 1, after `make ship`): say "mis ilm homme on?", "kas homme sajab?", "mis täna Eestis juhtus?" to the robot.
- SeAssert fix live (`2026-11-07-vic-anim-seassert.md` (docs/plans/archive/), patch 0012): `make ship`; its smoke must not show `nrgainv.c:191` — a recurrence after 0012 is a new bug.
- Active listening live (`2026-11-07-active-listening.md` (docs/plans/archive/) 5.2, volume 1, after `make ship`): its 5.2 run; wake word mid-clip (3.3); `journalctl -u wire-pod | grep 'clip gap'` (C2); G5 curl 423 (1.3); en-US phrase STT round trip (1.1).
- Hey Vector while listening live (`2026-11-08-hey-vector-while-listening.md` (docs/plans/archive/) 2.1, volume 1, after `make ship`): on/off by voice both languages in the PC voice; clock, name, one LLM ask → each answered once, no listen SPEAK.
- Memory M2 live (`2026-11-08-memory-m2.md` (docs/plans/archive/) 6.1, volume 1, after `make ship`): chat turn → line in `chipper/myvectorMemory/<esn>/`; tell a fact, "Run pass now" → `active` + evidence + diary; ask it back; `journalctl -u wire-pod | grep 'memory pass'` shows `guard=ok`.
- Worktree gate timing (stop rule): next `make syncwt` report — no-rebase ≤ 3 s, rebased gate ≤ 20 s; a re-gate seen in practice → reopen the gate-timing work.
- Shut-up-sleep live (`2026-11-07-shut-up-sleep.md` (docs/plans/archive/) 6.4, volume 1, after `make ship`): its 6.4 row; then `robot/openmic/probe.sh -m` et-EE + en-US → Stage 1 verdict, which re-cuts Stage 5.
- Ship speed rung 2 live (`2026-11-08-ship-speed.md` (docs/plans/archive/) 2.3 + Target): 3 server-lane `make ship` → its settings-gap awk ≤ 6 s per log and the Target one-liner (median push ≤ 33 s) exit 0; missed → pick rung 3 from that plan.

- Mis-heard topic words can't be replayed (12-04: "kiibi" → "tiibi", "kiivi"; "otsi uudiseid" → "otsin kuiduseid"; "semikonduktor" 4 spellings): mic capture is off. `mkdir -p ~/projects/my-vector/robot/work/et-stt/mic` saves each ask's audio + transcript for the STT domain-hints item below; `rmdir` it to stop.

### Rulings

- Rule: keep the "Värskete uudiste järgi" opener (`forkPrefillSet`) when a news block holds only SearXNG's undated keyword-fallback hits (Tavily late/capped)?
- et active listening: no Ollama model reached the `listenprobe` bar (`2026-11-07-et-listen-model.md` (docs/plans/archive/) W1) — next lever owed.
- PC voice loudness (V1): T1 `af_bella`/`cori` quieter than stock beyond 3 dB — rule.
- Listen-switch prompt line (`2026-11-08-hey-vector-while-listening.md` (docs/plans/archive/) H6): "never claim you switched active listening" breaks `TestPromptArmsLongAbout` (arm X 611 > `prompt.Budget(Ollama)` 600; ollama-et is 700) — raise the budget, drop arm X, trim a line, or skip it.

## Bugs

- ⚠ routeprobe arm P (`lengthRe`) dies on the Estonian persona; chainprobe dies on every arm (startup `lineQ` count check; P/C/L anchor on `lineQ`); `prompt.Store.seed` still seeds English+`WithSing`. Falsifier: a `TestPromptArms` case with `Templates[OllamaEt] = prompt.Default(prompt.OllamaEt)`.
- Wake-word barge-in never fires: "Pumpkin Hippo" mid-reply (12-06 16:18, 35 s reply, KG Interrupter up) raised no robot wake event and no interrupt · robot-side trigger-word detection while speaking (vic-anim/vic-engine), `kgsim_interrupt.go` consumer · `journalctl -u wire-pod | grep -c "source: wake word"` > 0 after a mid-reply wake word.
- OllamaEt reads junk page text aloud: "Kuulutus ei ole aktiivne!" from a kv.ee listing, "Suletud seifi ees on nimesilt." (2 of 10 news replies, `chainprobe -chain news.json -search -arms E`, 12-05) · `pkg/myvector/search` (which hit and why it passed `Relevant`: not investigated) · a `TestRelevant` or `clip` case from the logged hit
- ⚠ Voice fallback sends "" to TTS (`myvector voice fallback: tts 400 … non-empty string required`, search-news-quality C7) · `pkg/myvector/voice` · a unit test of the emptied sentence → no TTS call (`systematic-debugging` first).
- OllamaEt opener on results that miss the ask's topic: mis-heard "tiibi tootjate uudised" kept 2 of 5 hits on "tootja"/"finants" alone and apertus invented a Tibet story (`chainprobe -search`, 12-05) · `search.Relevant` or `forkPrefillSet` · that ask replays to "ei leidnud".
- apertus outside search agrees with a mis-heard term and reuses its previous reply ("semikondruktor on õige termin" ×3, 12-04 21:21–21:22; each ask alone answers "pooljuht", Claude Haiku 3/3) · the remembered chat on the `ollama-et` brain · `chainprobe -chained` on those 3 asks names "pooljuht".

## Assistant-owed

- STT domain hints (search-news-quality N8): faster-whisper `hotwords`/`initial_prompt` with market terms · `et-stt/server.py` · FLEURS et_ee WER no worse and "semikonduktor" heard in a recorded ask.
- W11 answer face (`archive/2026-11-10-silent-wait-visuals.md` (docs/plans/) W11, user-ruled A): with commands on, play `TTSLoopAnimation` while he answers, paused during an LLM `{{playAnimation}}` cue; `anim.sh` its clips first.
