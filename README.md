# my-vector

A Vector robot server that answers in Estonian and English with LLMs.

[![Check](https://github.com/KristjanHS/my-vector/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/KristjanHS/my-vector/actions/workflows/check.yml)
[![Docker](https://github.com/KristjanHS/my-vector/actions/workflows/docker-publish.yml/badge.svg)](https://github.com/KristjanHS/my-vector/actions/workflows/docker-publish.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/KristjanHS/my-vector/badge)](https://scorecard.dev/viewer/?uri=github.com/KristjanHS/my-vector)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

my-vector is a fork of [wire-pod](https://github.com/kercre123/wire-pod), the open-source server for the Anki [Vector](https://anki.bot/products/vector-robot) robot. It adds LLM answers, PC voices, Estonian speech recognition and a long-term memory.

<img src="docs/images/vector.jpg" alt="Vector robot on its charger; its face screen shows an answer in Estonian: Jah, sul on õigus, &quot;semikondaktor&quot; on õige termin." width="360">

<sub>With captions on, Vector shows its answer on the face screen while it speaks, here in Estonian.</sub>

## Quick start

my-vector needs both the server below and a robot that is unlocked and runs WireOS with this repo's firmware patches.

Prerequisites: Linux or WSL2 with systemd, Go 1.22 (on Debian and Fedora `setup.sh` installs it to `/usr/local/go` when missing), an NVIDIA GPU, [uv](https://docs.astral.sh/uv/), [Ollama](https://ollama.com), and Docker for the firmware build.

**1. Server.** When `setup.sh` asks for a speech-to-text service, keep the default (VOSK). `make daemon-enable` needs the Vosk library it installs.

```bash
git clone https://github.com/KristjanHS/my-vector.git && cd my-vector
sudo ./setup.sh
ollama pull gemma4:e4b-it-qat
make tts-setup tts-enable stt-setup stt-enable
make daemon-enable
```

**2. Robot on wire-pod.** Set Vector up on the server as upstream wire-pod describes ([docs/upstream.md](docs/upstream.md)).

**3. Unlock and install WireOS.** Follow slices 0–2 of the [unlock checklist](docs/plans/archive/2026-11-03-vector-unlock-wireos.md#checklist). `robot/unlock/verify-ota.sh` checks both downloads against pinned hashes and `robot/unlock/serve-ota.sh` serves them to the robot. The unlock rewrites the bootloader and cannot be undone.

**4. Patches.** Build WireOS with the patch series in `robot/firmware/series` and deploy it:

```bash
robot/firmware/apply.sh      # clones wire-os-victor into robot/work/ and applies the series
(cd robot/work/wire-os-victor && ./build/build-v.sh && ./build/deploy-v.sh)   # deploy-v.sh asks for the robot's IP once
robot/sshkey/keygen.sh       # once: the robot's new root SSH key, in the gitignored secrets/
robot/firmware/settings.sh   # robot settings: SSH keys, and trust in this server's CA
```

`settings.sh` reads the robot's facts through `robot/env.sh` (template: `robot/robot.env.example`). `make ship` runs these steps plus a robot smoke test, then pushes `main`.

`make help` lists every other target.

## What it does

| Feature | Where |
|---|---|
| LLM answers: each language picks its own LLM, local Ollama or Claude ([trial notes](docs/llm-trials.md)) | `chipper/pkg/myvector/llm`, `lang` |
| Prompts: an editable prompt template per language | `chipper/pkg/myvector/prompt` |
| Current questions go to web search and a weather forecast first | `chipper/pkg/myvector/search` |
| Camera: Vector describes what it sees | `chipper/pkg/myvector/photo` |
| Voices: Kokoro and Piper from a local TTS service, falling back to the robot's built-in text-to-speech | `tts/`, `chipper/pkg/myvector/voice` |
| Estonian speech recognition: faster-whisper with TalTech's Estonian Whisper model on the GPU ([Estonian models](docs/estonian-models.md)) | `et-stt/` |
| Long-term memory: a nightly pass pulls facts from finished conversations, merges them, rebuilds a short profile and keeps a diary | `chipper/pkg/myvector/memory` |
| Memory guard: the nightly pass is reverted if a fixed question loses its answer | `chipper/pkg/myvector/memory` |
| Follow-up listening: after each answer a yes/no call decides whether Vector listens again without the wake word, up to a capped chain | `chipper/pkg/myvector/followup` |
| Stays on the charger: WireOS plus a patch series keeps Vector docked and still answering "Hey Vector" | `robot/unlock/`, `robot/firmware/` |
| Sound lock: saying "shut up" or `make quiet` locks every robot sound path | `robot/quiet/` |
| Remote access: a Tailscale tunnel on the robot | `robot/tailscale/` |
| Keys: a replaced root SSH key, per-robot host keys and the server's own CA | `robot/sshkey/`, `robot/hostkey/`, `robot/epod/` |
| Robot firewall | `robot/netguard/` |
| WiFi: a page that roams between saved networks | `chipper/pkg/myvector/wifi` |

## How it works

The robot sends each voice request to chipper, wire-pod's Go server. chipper hands speech to the STT service (`et-stt/`, port 8092), sends the text to the LLM, and speaks the answer through the TTS service (`tts/`, port 8091).

The main design decision is where the fork ends. New code lives in `chipper/pkg/myvector` (36 packages) and reaches into upstream packages through added `fork_*.go` files. Only 15 upstream wire-pod files under `chipper/` and `vector-cloud/` are edited, and `make check` fails when an edit lands outside the list in `scripts/upstream-drift.sh`. That keeps merges from wire-pod small. Components and data flow: [docs/architecture.md](docs/architecture.md).

## How it was built

**What agents wrote.** I built my-vector with coding agents. Every change starts as a written plan and is built in small committed stages with tests; the plans made long work resumable from one session to the next. What the agents got wrong was mostly settling too early. One blamed an animation crash on memory corruption and archived the hunt as "no repro"; when the crash came back, a re-read of the call site found the real cause: the audio library passed a number in one processor register and the system library read it from another.

**What a human verified.** Each plan carries my rulings (`docs/plans/archive/`). Another agent picked a news-answer opener because it won the replay, accepting that it credited items to the wrong outlet; I rejected it and had new variants tested. And a one-language helper for the camera model would have stayed beside the general setting if I had not ruled it deleted. Behaviour on the robot itself is checked by hand (the live checks still owed are in [docs/backlog.md](docs/backlog.md)), and I run the suites CI skips on my own machine.

**How it is checked.** `make check` runs locally and in CI ([Tests](#tests)). A separate reviewer agent reads each finished range of stages with no prior context before the plan is archived. It caught what the passing stage tests could not: a memory fact I had removed on the settings page could still reach the model during the nightly pass. A hook runs gofmt on each Go file an agent edits (`.claude/hooks/gofmt-edited.sh`).

- [Hard debugging: the crash the agent blamed on memory corruption](docs/how-it-was-built.md#hard-debugging-the-crash-the-agent-blamed-on-memory-corruption)
- [Design rejected: the agent's winning opener credited the wrong source](docs/how-it-was-built.md#design-rejected-the-agents-winning-opener-credited-the-wrong-source)
- [Agent bug caught: a removed memory fact could still reach the model](docs/how-it-was-built.md#agent-bug-caught-a-removed-memory-fact-could-still-reach-the-model)
- [Agent debt deleted: the one-off vision helper the setting replaced](docs/how-it-was-built.md#agent-debt-deleted-the-one-off-vision-helper-the-setting-replaced)
- [Upstream merge: wire-pod's new token field left Ollama replies uncapped](docs/how-it-was-built.md#upstream-merge-wire-pods-new-token-field-left-ollama-replies-uncapped)

Map of the docs, plans and archived plans: [docs/README.md](docs/README.md). Method and agent configuration: [claudeconf](https://github.com/KristjanHS/claudeconf).

**For engineering managers:** this repo is one worked example of the delivery process I describe in
[claudeconf/docs/delivery-process.md](https://github.com/KristjanHS/claudeconf/blob/main/docs/delivery-process.md).
The measurements behind that process are in [claudeconf/docs/measurements](https://github.com/KristjanHS/claudeconf/blob/main/docs/measurements/README.md).

Outcomes, as shares of the commits an agent co-authored, from this repo's git history up to this
README's last edit (`python3 scripts/outcome_stats.py`; `make check` checks each figure against that history):

| Outcome | Share | Definition |
|---|---|---|
| Agent commits later reverted | 0% | non-merge commits with a `Co-Authored-By: Claude` trailer that a later `Revert` commit undoes |
| Agent commits that fix a review finding | 17% | the same commits whose subject is a `fix:` that names a review |

<!-- agentic-stats:start -->
| CI gate | Workflow | Runs on |
|---|---|---|
| Check | [`check.yml`](.github/workflows/check.yml) | pull_request, push |
| Docker | [`docker-publish.yml`](.github/workflows/docker-publish.yml) | pull_request, push |
| gitleaks | [`gitleaks.yml`](.github/workflows/gitleaks.yml) | pull_request, push |
| Scorecard supply-chain security | [`scorecard.yml`](.github/workflows/scorecard.yml) | push |

CI gates: workflows triggered on push / pull_request / merge_group; schedule- or dispatch-only ops jobs excluded; one that runs only on push checks a change after it is pushed and cannot block it.
<!-- agentic-stats:end -->

## Tests

`make check` runs the upstream-drift guard, shell syntax checks, the fork's Go tests and the host tests for the firmware patches. CI runs `make check` on each push and pull request to main ([check.yml](.github/workflows/check.yml)). The firmware checks that need a wire-os-victor clone skip there, as do the TTS and STT pytest suites, which need their venvs. On a fresh clone, first run `git remote add upstream https://github.com/kercre123/wire-pod.git && git fetch upstream main`: the drift guard compares against it. wire-pod's own workflow builds the Docker image and signs it with cosign on each push to main.

## Limitations

- STT needs an NVIDIA GPU, and the first `make stt-setup` downloads about 6 GB. The first `make tts-setup` downloads about 3 GB.
- wire-pod, TTS and STT run as systemd units, so the host needs systemd (enable it under WSL2).
- The robot must be unlocked and run WireOS with the 22 patches in `robot/firmware/series`.
- Only English (`en-US`) and Estonian (`et-EE`) are wired in (`lang.Supported` in `chipper/pkg/myvector/lang`).
- Pairing, robot setup and the built-in voice commands are upstream wire-pod's. I add to them and do not replace them, so the robot must be set up on wire-pod first.
- Claude answers need an Anthropic API key, and web search and the weather forecast need an internet connection. Only the local Ollama answers work offline.
- CI skips the firmware checks that need a wire-os-victor clone and the TTS and STT pytest suites. I run those on my own machine.
- Behaviour on the robot itself is checked by hand, and the live checks still owed are listed in [docs/backlog.md](docs/backlog.md).

## Credits

Built on [wire-pod](https://github.com/kercre123/wire-pod) by Kerigan Creighton. Its overview, install links and full credits list are in [docs/upstream.md](docs/upstream.md).

## License

MIT, under three upstream notices that are kept as they are: [LICENSE](LICENSE) (Copyright (c) 2022 Kerigan Creighton, wire-pod), [chipper/LICENSE](chipper/LICENSE) and [vector-cloud/LICENSE](vector-cloud/LICENSE) (both Copyright (c) 2021 Digital Dream Labs).
