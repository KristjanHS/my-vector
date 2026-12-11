#!/usr/bin/env bash
# Host test of robot/tailscale/doctor.sh (make check): a fake ssh answers per target; tailnet ssh works only while $tmp/up exists.
set -euo pipefail
export DOTFILES_DIR=/nonexistent MY_VECTOR_OVERLAY_DIR=/nonexistent # never this host's settings layers
here=$(cd "$(dirname "$0")" && pwd)
main=$(dirname "$(git -C "$here" rev-parse --path-format=absolute --git-common-dir)")
tmp=$(mktemp -d "$main/robot/work/tailscale-test.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
die() { echo "FAIL: tailscale doctor test: $*" >&2; exit 1; }

mkdir -p "$tmp/bin"
cat >"$tmp/bin/ssh" <<'EOF'
#!/usr/bin/env bash
while (($#)); do case $1 in -i | -o) shift 2 ;; root@*) to=${1#root@}; shift; break ;; *) shift ;; esac; done
if [[ $to == 192.0.2.100 ]]; then [[ -e $FAKE/up ]] || { echo "ssh: fake failure"; exit "${FAKE_TS_RC:-255}"; }; exit 0; fi
[[ -n ${FAKE_PROBE:-} ]] || exit 255 # no LAN ssh
case $* in *restart*) echo restart >>"$FAKE/calls"; : >"$FAKE/up" ;; *) printf '%s\n' "$FAKE_PROBE" "Sat 2026-12-05 16:42:58 EET" "${FAKE_CRASH:-}" ;; esac
EOF
# shellcheck disable=SC2016 # expands in the fake
printf '#!/bin/sh\n[ "${FAKE_PING:-down}" = up ]\n' >"$tmp/bin/ping"
printf '#!/bin/sh\n:\n' >"$tmp/bin/sleep"
chmod +x "$tmp/bin/"*
: >"$tmp/key"
printf '%s\n' ROBOT_ESN=0 ROBOT_IP=192.0.2.100 ROBOT_LAN_IP=192.0.2.9 ROBOT_SERVER=x "ROBOT_KEY=$tmp/key" >"$tmp/robot.env"
run() { # [VAR=value…] -- [doctor.sh args]; tailnet down unless $tmp/up exists
  local envs=(); while [[ $1 != -- ]]; do envs+=("$1"); shift; done; shift
  env PATH="$tmp/bin:$PATH" ROBOT_ENV="$tmp/robot.env" FAKE="$tmp" "${envs[@]}" "$here/../doctor.sh" "$@" 2>&1
}

: >"$tmp/up"
out=$(run -- ) || die "tailnet up: exit $?: $out"
[[ $out == ok:* ]] || die "tailnet up out: $out"
rm "$tmp/up"

# connman started after tailscaled, tailscale0 down: the 2026-12-05 signature
if out=$(run "FAKE_PROBE=active down 900 300" "FAKE_CRASH=12-05 16:42:54" -- --brief); then die "connman restart passed: $out"; fi
[[ $out == "FAIL: tunnel down: connman restarted on Vector (Sat 2026-12-05 16:42:58 EET)"*"newest connmand abort in the kept log: 12-05 16:42:54; fix: robot/tailscale/doctor.sh --heal" ]] || die "connman verdict: $out"
out=$(run "FAKE_PROBE=active down 900 300" --) || :
[[ $out == *"switched tailscale0 off; fix:"* ]] || die "connman verdict without a kept abort line: $out"
if out=$(run "FAKE_PROBE=active down 300 900" --); then die "plain tunnel down passed: $out"; fi
[[ $out == *"connman has not started since tailscaled did; fix:"* ]] || die "plain tunnel-down verdict: $out"
if out=$(run "FAKE_PROBE=inactive down 300 900" --); then die "dead tailscaled passed: $out"; fi
[[ $out == *"tailscaled is not running"*"--heal" ]] || die "dead tailscaled verdict: $out"
# tailscale0 up on the robot: a restart there would fix nothing, so no heal is offered, and --heal restarts nothing
if out=$(run "FAKE_PROBE=active up 900 300" -- --heal); then die "PC-side fault passed: $out"; fi
[[ $out == *"tailscale status"* && $out != *"--heal"* && ! -e $tmp/calls ]] || die "PC-side verdict: $out"
if out=$(run FAKE_PING=up --); then die "LAN ssh refused passed: $out"; fi
[[ $out == *"answers ping on the LAN"* ]] || die "ping-only verdict: $out"
if out=$(run --); then die "offline passed: $out"; fi
[[ $out == *"neither the tailnet nor the LAN"* ]] || die "offline verdict: $out"

out=$(run "FAKE_PROBE=active down 900 300" -- --heal) || die "--heal exit $?: $out"
[[ $out == "was: tunnel down: connman restarted"*"ok: healed"* && $(cat "$tmp/calls") == restart ]] || die "--heal out: $out"

# wifi.sh adds the verdict to a failed connection (ssh 255) only; a remote step's own failure names no tunnel
wifi() { env PATH="$tmp/bin:$PATH" ROBOT_ENV="$tmp/robot.env" FAKE="$tmp" MYVECTOR_QUIET_FILE="$tmp/none" "$@" "$here/../../wifi/wifi.sh" status 2>&1; }
rm "$tmp/up"
if out=$(wifi "FAKE_PROBE=active down 900 300"); then die "wifi.sh status passed with the tailnet down: $out"; fi
[[ $out == "wifi: SSH to 192.0.2.100 failed: ssh: fake failure. tunnel down: connman restarted"*"--heal" ]] || die "wifi.sh verdict: $out"
if out=$(wifi "FAKE_PROBE=active down 900 300" FAKE_TS_RC=1); then die "wifi.sh status passed on a remote failure: $out"; fi
[[ $out == "wifi: SSH to 192.0.2.100 failed: ssh: fake failure" ]] || die "wifi.sh remote-failure message: $out"
echo "tailscale doctor test OK"
