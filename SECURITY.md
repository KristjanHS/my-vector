# Security policy

my-vector is a self-hosted server stack for a home robot: a fork of [wire-pod](https://github.com/kercre123/wire-pod), the open-source server for the Anki Vector robot, with LLM answers, PC voices, Estonian speech recognition and a long-term memory added on top.

## Supported version

Only the latest commit on `main` is supported. Fixes land on `main`; older commits and tags get no backports.

## In scope

- This repo's own code and scripts: `chipper/pkg/myvector/`, the `fork_*.go` glue files, `tts/`, `et-stt/`, `scripts/`, `robot/` (including the firmware patch series in `robot/firmware/`), `setup.sh`, `update.sh` and the `Makefile`.
- The CI workflows under `.github/workflows/`.
- The Docker image that `docker-publish.yml` builds, signs and publishes to `ghcr.io/kristjanhs/my-vector`.
- Any secret committed to this repo by mistake: keys, tokens, certificates or robot state. These belong in the gitignored `secrets/` folder and must never be tracked.

## Out of scope

- Upstream projects this repo forks, vendors or installs: [wire-pod](https://github.com/kercre123/wire-pod) (the upstream code under `chipper/`), Digital Dream Labs' `vector-cloud/`, Vosk, and the third-party models and services it calls, such as Ollama, Kokoro, Piper and faster-whisper. Report issues in those to their own maintainers. If an upstream issue is reachable only through this repo's changes, it is in scope here.
- The robot's firmware itself (WireOS and the original Anki/Digital Dream Labs software). Only this repo's patch series on top of it is in scope.

## Reporting a vulnerability

Please report privately through GitHub: open the repo's **Security** tab and choose **Report a vulnerability**. Do not open a public issue or pull request for a security problem.

Include what is affected (file, script, workflow or image tag), how to reproduce it, and what an attacker could do with it. Replies and the fix are tracked on that private advisory.
