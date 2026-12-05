# README photo: Vector's face showing what my-vector adds

Status: ✅ SHIPPED (Stages 1–3 in ship/20261204-1858-5a2b59b, smoke A2 ok). Stage 4 eyeball + Stage 5 photo → `docs/backlog.md` §OWED[USER].

## Goal

One photo of the docked robot whose **face screen shows a real my-vector feature**, readable in the README at 420px:
e.g. the Estonian question it just heard and the start of the LLM answer. Done when the README image is my own photo,
the credit line is gone, and the screen content came from a shipped code path — not a one-off picture pushed only for the shot.

## Facts (recon 2026-12-04)

- Screen: 184×96 RGB565 (`chipper/pkg/wirepod/sdkapp/fork_smoke.go:23-24`); frames go out via `DisplayFaceImageRGB`
  (`vector-cloud/gateway/message_handler.go:828`, 600-px chunks, 17664 px total).
- Precedent endpoint: `GET /api-sdk/fork_face?serial=` (`fork_smoke.go:29`, handler `forkFace` :92) draws a solid frame for 2 s.
- No text-on-face path exists: answers are spoken only (`forkSayText` in `ttr/fork_say.go`; LLM in `ttr/fork_prompt.go` `forkAIReq` :54).
- Memory: `ttr/fork_memory.go` (`forkMemoryPass` :40). Language: `pkg/vars/fork_lang.go` (`ForkLanguage`).
- Robot smoke: `make robot-test` → `robot/firmware/smoke.sh` step A2 (:222) already calls `sdk fork_face`.

## Stage 0 — [USER DECISION] what the screen shows

| Option | Screen | Shows off |
|---|---|---|
| A. Live captions (recommended) | heard question (ET) on top, first words of the answer below, while it speaks | Estonian STT + LLM, every answer |
| B. Memory card | "Mäletan: …" — one recalled fact | long-term memory |
| C. Both | caption normally; memory card when an answer used a recalled fact | all three |

Ruled 2026-12-04: **A**, captions behind a setting (default off). Long answers: one still frame, answer cut with `…`,
held until speech ends (no paging). Stage 4 `make ship` is run by Claude after review; a 401 from web auth stops it there.

## Stage 1 — text → 184×96 RGB565 frame (pure function)

- New package `chipper/pkg/myvector/caption` (sdkapp and ttr both use it): `Frame(heard, answer string) []byte` (big-endian RGB565, as `forkFace`) — word wrap, 1 heard + 3 answer lines,
  white on black, font from `golang.org/x/image/font/gofont` (BSD; `x/image v0.10.0` is already an indirect dep in `chipper/go.mod`; covers õ ä ö ü š ž — **verify**, `basicfont` does not cover š ž).
- Test `caption_test.go`: len == 2·17664; each of `õäöüšž` draws pixels; over-long text truncates with `…`.
- Falsifier: `cd chipper && go test ./pkg/myvector/caption`.

## Stage 2 — endpoint `GET /api-sdk/fork_caption?serial=&text=&ms=`

- Register beside `fork_face` (`fork_smoke.go:29`); `ms` default 6000, cap 30000; empty text → 400.
- Extend `smoke.sh` A2 to call it once with an Estonian string; `make check` stays green.

## Stage 3 — captions on real answers (option A path)

- `forkBegin` records the heard text per ESN; `forkSayText` takes the turn's first sentence as the answer and re-sends the frame
  (2.5 s duration, every 2 s) while `voice.Speak` runs — `caption.Hold`.
- Setting: `voice.Settings.Captions` (`"captions"` in myvectorConfig.json), checkbox in the voice settings page; default off.
- Test: setting off → no `DisplayFaceImageRGB` call (fake client); on → one call with the caption frame.

## Stage 4 — ship + verify on the robot

- Blocked until `2026-11-11-webui-auth.md (docs/plans/)` Stage 3.2 lands (HEAD has web auth wired; scripts would get 401).
- `make ship` (firmware unchanged → server-only smoke). Ask one Estonian question; caption visible and legible from ~40 cm.
- Captions setting on first; with `commands_enable` off, the caption stays up through an answer > 4 s (speaking anim may retake the face).

## Stage 5 — [USER] take the photo

- Docked, lit from the side (the screen glares under overhead light), face filling ~⅓ of the frame, caption mid-answer.
  Phone burst mode while it speaks; pick the sharpest screen. Same session can record the owed ≤30 s video
  (`archive/2026-11-24-readme-trails.md` Stage 4).
- Replace `docs/images/vector.jpg` (resize to ~960px wide, strip EXIF location: `exiftool -all= file.jpg`),
  delete the `<sub>Photo: Ian Hughes …</sub>` line, update the alt text to say what the screen shows.

## Stage 6 — review

- `make check`; code-reviewer over the stage range; README renders (image + alt) on GitHub after push.
