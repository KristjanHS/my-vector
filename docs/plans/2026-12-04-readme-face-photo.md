# README photo: Vector's face showing what my-vector adds

Status: PLANNED (2026-12-04). Replaces the borrowed Commons photo (`docs/images/vector.jpg`, CC BY credit line in README) with my own shot.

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

Default if unruled: A, captions behind a setting (default off), so stock behaviour is unchanged.

## Stage 1 — text → 184×96 RGB565 frame (pure function)

- New `chipper/pkg/wirepod/sdkapp/fork_caption.go`: `forkCaptionFrame(lines []string) []uint16` — word wrap, 2–4 lines,
  white on black, font from `golang.org/x/image/font/gofont` (BSD; `x/image v0.10.0` is already an indirect dep in `chipper/go.mod`; covers õ ä ö ü š ž — **verify**, `basicfont` does not cover š ž).
- Test `fork_caption_test.go`: len == 17664; a glyph-bearing row is non-zero for each of `õäöüšž`; over-long text truncates with `…`.
- Falsifier: `cd chipper && go test ./pkg/wirepod/sdkapp -run Caption`.

## Stage 2 — endpoint `GET /api-sdk/fork_caption?serial=&text=&ms=`

- Register beside `fork_face` (`fork_smoke.go:29`); `ms` default 6000, cap 30000; empty text → 400.
- Extend `smoke.sh` A2 to call it once with an Estonian string; `make check` stays green.

## Stage 3 — captions on real answers (option A path)

- After `forkAIReq` returns and before/with `forkSayText`, push `[heard, answer-prefix]` for the speech duration when the setting is on.
- Setting lives with the other fork settings (grep `ForkLanguage` for the pattern); default off; web UI toggle only if trivial.
- Test: setting off → no `DisplayFaceImageRGB` call (fake client); on → one call with the caption frame.

## Stage 4 — ship + verify on the robot

- `make ship` (firmware unchanged → server-only smoke). Ask one Estonian question; caption visible and legible from ~40 cm.

## Stage 5 — [USER] take the photo

- Docked, lit from the side (the screen glares under overhead light), face filling ~⅓ of the frame, caption mid-answer.
  Phone burst mode while it speaks; pick the sharpest screen. Same session can record the owed ≤30 s video
  (`archive/2026-11-24-readme-trails.md` Stage 4).
- Replace `docs/images/vector.jpg` (resize to ~960px wide, strip EXIF location: `exiftool -all= file.jpg`),
  delete the `<sub>Photo: Ian Hughes …</sub>` line, update the alt text to say what the screen shows.

## Stage 6 — review

- `make check`; code-reviewer over the stage range; README renders (image + alt) on GitHub after push.
