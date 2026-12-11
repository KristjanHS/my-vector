# Changelog

Notable changes to my-vector, newest release first.

## v0.1.0

First tagged release. Everything below is in it.

### Answers

- Each language picks its own LLM, local Ollama or Claude, behind an editable prompt template
  (`chipper/pkg/myvector/llm`, `prompt`).
- Current questions go to web search (Tavily, then SearXNG) and a weather forecast before the LLM answers
  (`chipper/pkg/myvector/search`).
- Vector can describe what its camera sees (`chipper/pkg/myvector/photo`).
- Follow-up listening: after each answer a yes/no call decides whether Vector listens again without the
  wake word, up to a capped chain (`chipper/pkg/myvector/followup`).
- English (`en-US`) and Estonian (`et-EE`) are wired in (`chipper/pkg/myvector/lang`).

### Speech

- A local TTS service on port 8091 with Kokoro and Piper voices, falling back to the robot's built-in
  text-to-speech (`tts/`).
- A local STT service on port 8092: faster-whisper with an Estonian Whisper model on the GPU
  (`et-stt/`).
- `make tts-setup`, `make stt-setup` and the matching `-enable` targets build the venvs, fetch the models
  and run both services as systemd units.

### Memory

- A nightly pass pulls facts from finished conversations, merges them, rebuilds a short profile and keeps
  a diary (`chipper/pkg/myvector/memory`).
- A guard reverts the pass if a fixed question loses its answer.

### Robot

- WireOS plus a patch series that keeps Vector on the charger and still answering "Hey Vector"
  (`robot/firmware/`, with `series` listing the order).
- A sound lock: saying "shut up" or running `make quiet` blocks every robot sound path, and
  `make unquiet` lifts it (`robot/quiet/`).
- Network: a Tailscale tunnel on the robot, a replaced root SSH key, per-robot host keys, the server's own
  CA, a robot firewall, and a WiFi page that roams between saved networks (`robot/tailscale/`,
  `robot/netguard/`, `robot/sshkey/`, `robot/hostkey/`, `chipper/pkg/myvector/wifi`).
- `make robot-test` runs an on-robot smoke test against the docked robot.

### Running it

- wire-pod's `setup.sh` now writes the server certificates to the gitignored `secrets/server/certs/`
  instead of `./certs`. `make daemon-enable` runs the server as a systemd unit that builds and runs the pinned commit.
- `make start` starts SearXNG if it is down and restarts the server; `make server-pin` pins the server to
  the committed HEAD.
- `make ship` checks and ships committed HEAD. It builds and deploys the firmware only when its tree
  differs from the robot's, and otherwise runs a server-only smoke test.
- `make help` lists every target.

### Fork boundary and checks

- New code lives in `chipper/pkg/myvector` and reaches into upstream packages through added `fork_*.go`
  files. `scripts/upstream-drift.sh` lists the few upstream files that are edited, and `make check` fails
  when an edit lands outside that list.
- `make check` runs the drift guard, shell syntax checks, the fork's Go tests, the host tests for the
  firmware patches, and a check that dated doc cites resolve. CI runs it on each push and pull request
  to main.
- The Docker build fetches Go modules one at a time with retries (`docker/go-mod-download.sh`), so a
  dropped proxy stream no longer fails the build. The build-and-sign workflow itself is wire-pod's.

### Docs

- `docs/architecture.md` covers the robot, the PC services and their ports, the data flow of one spoken
  ask, and the main design decisions with what was rejected.
- `docs/how-it-was-built.md` walks worked trails from plan to commits to review.
- `docs/estonian-models.md`, `docs/model-prompt-formats.md` and `docs/llm-trials.md` cover the models,
  their prompt formats and the LLM trials.
- `docs/crash-debugging.md` is a runbook for robot crashes, and `docs/backlog.md` lists open work.
- `docs/README.md` maps every doc, the active plans in `docs/plans/` and the closed ones in
  `docs/plans/archive/`.
