# Upstream PR candidates

## kercre123/wire-pod
- Held behavior control busy-spins a CPU core (`select` with `default: continue`): block on `<-stop` in `chipper/pkg/wirepod/sdkapp/bcassume.go:60` (661072b).
- `LogUI`/`LogTray` append to the shared log buffers from many goroutines (data race): take a mutex in `chipper/pkg/logger/logger.go:38` and in the `get_logs` readers of `chipper/pkg/wirepod/config-ws/webserver.go` (fccaa83).
- `{{cmd}}` with no `||` panics on `cmdPlusParam[1]`: pad the split with `""` in `chipper/pkg/wirepod/ttr/kgsim_cmds.go:201` (ff446cf).
- `DoGetImage` panics on a choice-less stream chunk (`Choices[0]`) and on an empty reply (`fullRespSlice[0]`): guard both in `chipper/pkg/wirepod/ttr/kgsim_cmds.go:543` and `:509` (7829a54).
- `DoGetImage` speak loop waits forever after a non-EOF stream error or an interrupt: set `isDone` and wake it in `chipper/pkg/wirepod/ttr/kgsim_cmds.go:540`, end it on stop at `:564` (7829a54).
- Speak loop hangs when the non-blocking `speakReady` send is lost (lost wakeup): re-check the slice after every wake in `chipper/pkg/wirepod/ttr/kgsim.go:457` and `kgsim_cmds.go:564` (3fe2a0e).
- A mid-stream LLM error or empty chunk leaves the turn hung and the searching animation looping: end the turn and the wait in `chipper/pkg/wirepod/ttr/kgsim.go:359` (e796a11).
- Unbuffered `stopStop` send blocks with no listener, and the interrupter's event stream and `stopStop` rangers outlive the answer: buffer it and close both in `chipper/pkg/wirepod/ttr/kgsim.go:202` and `:401` (86c21ed).
- Stream splitter cuts sentences inside numbers (`3.14`, `10.10`) and drops text after a second separator (`splitResp[1]`): loop a real sentence splitter in `chipper/pkg/wirepod/ttr/kgsim.go:373` and `kgsim_cmds.go:549` (e7880c6).
- A blank remainder after the last punctuation mark is appended as an empty TTS chunk: skip it in `chipper/pkg/wirepod/ttr/kgsim.go:337` and `kgsim_cmds.go:522` (135b0a0).
- Every LLM answer and every `GetRobot` call dials a new `vector.New` gRPC conn that is never closed: share one conn per robot in `chipper/pkg/wirepod/ttr/kgsim.go:220`, `:518` and `chipper/pkg/vars/vars.go:434` (9bd8c25).
- Partial intent match uses `strings.Contains`, so a keyphrase matches inside a longer word: match whole words in `chipper/pkg/wirepod/ttr/matchIntentSend.go:298` (fb6deef).
- Ollama's OpenAI endpoint ignores `max_completion_tokens` (set since #521): send `max_tokens` for Ollama in `chipper/pkg/wirepod/ttr/kgsim.go` (c3d47cd, shim: `chipper/pkg/wirepod/ttr/fork_prompt.go`).
- One `go mod download` fails the image build when the module proxy resets an HTTP/2 stream: download per module with retries in `dockerfile:64` and `:90` (67d6f3a, script: `docker/go-mod-download.sh`).
- `.dockerignore` lists `Dockerfile` but the file is `dockerfile`: add the lowercase name in `.dockerignore:9` (b9bf620).

## os-vector/wire-os-victor
- CMake logs "Could NOT find WinSock" on every non-Windows build: wrap the lookup in `if (WIN32)` in `lib/util/source/3rd/civetweb/src/CMakeLists.txt` (b9ed943, patch: `robot/firmware/0004-quiet-winsock.patch`).
- vic-anim `SeAssert: se_lib/nrgainv.c:191` then SIGILL: soft-float `libsignalessence_softfp.a` calls `__isinff` and `sin` unbridged; bridge both in `math_abi_bridge.c` (97812eb, patch: `robot/firmware/0012-se-isinff-bridge.patch`).
- WifiWatcher never resets its failed-autoconnect count, so scattered failures restart wpa_supplicant + connman: reset it while on WiFi in `platform/switchboard/switchboardd/wifiWatcher.cpp` (3eb46d6, patch: `robot/firmware/0013-wifi-watcher-reset.patch`).
- SDK audio: a dropped stream starves the Wwise plugin, Cancel stops nothing (event id passed as game object), an unposted Complete holds the slot: fix in `animProcess/src/cozmoAnim/audio/sdkAudioComponent.cpp` (28f8211, patch: `robot/firmware/0019-sdk-audio-orphan.patch`).
- SDK audio: overlapping `ExternalAudioStreamPlayback` streams land on each other: one stream at a time plus Cancel on an unfinished close in `cloud/cloud/message_handler.go` (28f8211, patch: `robot/firmware/0019-sdk-audio-orphan.patch`).
- SDK audio: a refused second stream's close cuts the first one's buffered audio: carry a `stream_id` through gateway proto, CLAD, vic-engine and vic-anim (7829a54, patch: `robot/firmware/0021-sdk-audio-prepare-race.patch`).

## Not upstreamable (local-only)
- wire-pod: Estonian (et-EE) intents, STT router, timer/weather/GetText forms and diacritics filter (`chipper/pkg/vars/vars.go`, `chipper/pkg/wirepod/preqs/server.go`, `chipper/pkg/wirepod/ttr/weather.go`).
- wire-pod: prompt templates, canned replies, memory, follow-up listening, photo-turn and wait-face hooks in `chipper/pkg/wirepod/ttr/kgsim.go` and `kgsim_cmds.go`.
- wire-pod: web auth wrapper and fork page links (`chipper/pkg/wirepod/sdkapp/server.go`, `chipper/webroot/index.html`).
- wire-pod: certs moved to `secrets/server/certs` (`setup.sh`), `.gitignore`/`.dockerignore` fork entries, fork `README.md`, usage ledger and mic capture.
- wire-os-victor: charger, lift and motor locks, drive guard (`0001`, `0002`, `0005`, `0006`).
- wire-os-victor: quiet/sound tuning and sleep window (`0003`, `0008`, `0009`, `0011`, `0017`, `0018`, `0020`, `0022`).
- wire-os-victor: debug-log intent, PC voice, mic stream, WiFi-job stand-aside half of `0013` (`0007`, `0010`, `0016`).
- wire-os-victor: deploy key override and dropping the escapepod root CA (`0014`, `0015`) — generic in idea, but tied to this fork's key and cert layout.
