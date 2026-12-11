#!/usr/bin/env bash
# scripts/lib/settings.sh layer precedence (defaults < overlay < robot.env), the overlay dir's resolution (env, else the
# scripts/settings.local.env pointer file, else none) and robot/env.sh's --no-defaults SETUP.
set -euo pipefail
dir=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir -p "$t/priv" "$t/alt" "$t/co/scripts/lib"
printf 'ROBOT_IP=10.0.0.5\n' >"$t/alt/settings.env"
printf 'PC_LAN_IP=10.0.0.1\nPC_TAILNET_IP=10.0.0.4\nROBOT_IP=10.0.0.3\nROBOT_ESN=0000abcd\nROBOT_SERVER=http://localhost:1\nMY_VECTOR_OVERLAY_DIR=/elsewhere\nOTHER_PROJECT_OVERLAY_DIR=%s\n' "$t/alt" >"$t/priv/settings.env"
touch "$t/key"; printf 'ROBOT_KEY=%s\n' "$t/key" >"$t/robot.env"
nbad=0; fail() { echo "FAIL settings: $*" >&2; nbad=$((nbad + 1)); } # report every failing case, exit 1 at the end
# Overlay resolution, one case per branch, in a copied checkout that owns its pointer file (the ceiling keeps git out of a parent repo).
cp "$dir/scripts/lib/settings.sh" "$t/co/scripts/lib/"; cp "$dir/scripts/settings.defaults.env" "$t/co/scripts/"
export GIT_CEILING_DIRECTORIES=$t; unset MY_VECTOR_OVERLAY_DIR
ptr=$t/co/scripts/settings.local.env
printf '# c\nPTR_ONLY=1\nMY_VECTOR_OVERLAY_DIR=%s\nMY_VECTOR_OVERLAY_DIR=%s\nOTHER_PROJECT_OVERLAY_DIR=%s\n' "$t/alt" "$t/priv" "$t/alt" >"$ptr" # last pointer line wins + another project's
robot() { bash "$t/co/scripts/lib/settings.sh" --dump --no-defaults | sed -n 's/^\(ROBOT_ESN\|ROBOT_IP\|PTR_ONLY\)=//p' | tr '\n' ' '; }
[[ $(robot) == "0000abcd 10.0.0.3 " ]] || fail "env unset: the pointer file's overlay must load (and the pointer file is no layer), got: $(robot)"
[[ $(MY_VECTOR_OVERLAY_DIR=$t/alt robot) == "10.0.0.5 " ]] || fail "env set: it must win over the pointer file, got: $(MY_VECTOR_OVERLAY_DIR=$t/alt robot)"
[[ $(MY_VECTOR_OVERLAY_DIR='' robot) == "" ]] || fail "env set empty: no overlay, got: $(MY_VECTOR_OVERLAY_DIR='' robot)"
printf 'MY_VECTOR_OVERLAY_DIR=%s\nA=x y\n' "$t/priv" >"$ptr"
rc=0; err=$(bash "$t/co/scripts/lib/settings.sh" --dump --no-defaults 2>&1) || rc=$?
[[ $rc == 1 && $err == "settings: $ptr:2: invalid line" ]] || fail "an invalid pointer file must fail the load, got rc=$rc: $err"
printf 'OTHER_PROJECT_OVERLAY_DIR=%s\n' "$t/alt" >"$ptr"
[[ $(robot) == "" ]] || fail "env unset, pointer file without our key: no overlay, got: $(robot)"
rm "$ptr"
# A linked worktree reads the main checkout's pointer file (git-common-dir), never its own gitignored absence.
if g=$(cd "$t" && git init -q main 2>&1 && mkdir -p main/scripts/lib && cp "$t/co/scripts/lib/settings.sh" main/scripts/lib/ && git -C main add -A &&
  git -C main -c user.name=t -c user.email=t@invalid commit -qm i 2>&1 && git -C main worktree add -q "$t/wt" 2>&1); then
  printf 'MY_VECTOR_OVERLAY_DIR=%s\n' "$t/alt" >"$t/main/scripts/settings.local.env"
  got=$(env -u GIT_CEILING_DIRECTORIES bash "$t/wt/scripts/lib/settings.sh" --dump --no-defaults)
  [[ $got == ROBOT_IP=10.0.0.5 ]] || fail "worktree: the main checkout's pointer file must resolve the overlay, got: $got"
else fail "worktree fixture: $g"; fi
# shellcheck disable=SC2016 # the inner bash expands them
nl=$(bash -c '. "$0/scripts/lib/settings.sh"; settings_layers --no-defaults' "$t/co")
[[ -z $nl ]] || fail "neither env nor pointer file: want no layer (no default overlay path), got: $nl"
export MY_VECTOR_OVERLAY_DIR=$t/priv # every case below: the real checkout's loader, the overlay from the environment
# shellcheck disable=SC2016 # the inner bash expands them
got=$(bash -c '. "$0/scripts/lib/settings.sh"; settings_load --no-defaults; echo "$MY_VECTOR_OVERLAY_DIR"' "$dir")
[[ $got == "$t/priv" ]] || fail "settings_load let a layer's pointer line overwrite the caller's MY_VECTOR_OVERLAY_DIR: $got"
dump=$(bash "$dir/scripts/lib/settings.sh" --dump)
ptr=$(grep -E '^[A-Za-z0-9_]*_OVERLAY_DIR=' <<<"$dump" || true)
[[ -z $ptr ]] || fail "--dump printed an *_OVERLAY_DIR pointer (a child would see it as env set): $ptr"
# shellcheck disable=SC2016 # the inner bash expands them
got=$(env -u OTHER_PROJECT_OVERLAY_DIR bash -c '. "$0/scripts/lib/settings.sh"; settings_load; env | grep -E "^(MY_VECTOR_OVERLAY_DIR=/elsewhere|OTHER_PROJECT_OVERLAY_DIR=)" || true' "$dir")
[[ -z $got ]] || fail "settings_load exported a layer's *_OVERLAY_DIR line: $got"
for want in PC_LAN_IP=10.0.0.1 ROBOT_IP=10.0.0.3 ROBOT_ESN=0000abcd PHONE_TAILNET_IP=192.0.2.53; do
  grep -qx "$want" <<<"$dump" || fail "--dump lacks $want: $dump"
done
nd=$(bash "$dir/scripts/lib/settings.sh" --dump --no-defaults)
grep -qx ROBOT_IP=10.0.0.3 <<<"$nd" || fail "--no-defaults dropped the overlay layer: $nd"
if grep -q '^PHONE_TAILNET_IP=' <<<"$nd"; then fail "--no-defaults leaked a public default"; fi
rc=0; bash "$dir/scripts/lib/settings.sh" --dump --no-default >/dev/null 2>&1 || rc=$?
[[ $rc == 2 ]] || fail "settings.sh accepted a mistyped --no-defaults (rc=$rc)"
grep -qx 'define ROBOT_IP = 10.0.0.3' <<<"$("$dir/scripts/guard-nft.sh" </dev/null)" || fail "guard-nft.sh ignores the overlay layer"
# shellcheck disable=SC2016 # the inner bash expands them
envsh() { env -u ESN -u SERVER -u ROBOT_TTS_URL -u ROBOT_IP -u MYVECTOR_EPOD_DIR ROBOT_ENV="$1" bash -c 'silent=1; . "$0/robot/env.sh"; echo "$ip $esn $tts_url"' "$dir"; }
[[ $(envsh "$t/robot.env") == "10.0.0.3 0000abcd http://10.0.0.4:8091" ]] || fail "env.sh layering: $(envsh "$t/robot.env" 2>&1)"
echo ROBOT_IP=10.0.0.9 >>"$t/robot.env"
[[ $(envsh "$t/robot.env") == "10.0.0.9 "* ]] || fail "robot.env does not override the settings layers"
export MY_VECTOR_OVERLAY_DIR=/nonexistent
printf 'ROBOT_KEY=%s\nROBOT_ESN=0000abcd\nROBOT_SERVER=http://localhost:1\n' "$t/key" >"$t/bare.env" # all but ROBOT_IP
rc=0; out=$(envsh "$t/bare.env" 2>&1) || rc=$?
[[ $rc == 2 && $out == SETUP:* ]] || fail "no layers: want SETUP exit 2 (public placeholders must not reach env.sh), got rc=$rc: $out"
# Parser contract (same as hands-on-llm's reader): a layer is parsed, never executed. One layer per case, alone via --dump.
mkdir -p "$t/case"; cf=$t/case/settings.env
load() { # load <file content>: sets rc, out (the dump), err (stderr)
  printf '%s' "$1" >"$cf"
  rc=0; out=$(MY_VECTOR_OVERLAY_DIR=$t/case bash "$dir/scripts/lib/settings.sh" --dump --no-defaults 2>"$t/err") || rc=$?
  err=$(<"$t/err")
}
reject() { # reject <file content> <what> [lineno]: non-zero, and stderr is only the invalid-line message (never the value)
  load "$1"
  [[ $rc != 0 ]] || { fail "accepted $2: $out"; return; }
  [[ $err == "settings: $cf:${3:-1}: invalid line" ]] || fail "$2: want only the invalid-line message, got: $err"
}
load $'# c\n\nK=$(>'"$t"$'/pwned)\n'
# shellcheck disable=SC2016 # literal layer text, never expanded
[[ ! -e $t/pwned ]] || fail 'a layer line was executed: K=$(>marker) created the marker'
[[ $rc != 0 && $err == "settings: $cf:3: invalid line" ]] || fail "K=\$(>marker) on line 3: rc=$rc err=$err"
# shellcheck disable=SC2016 # literal layer text, never expanded
reject $'K=$(id)\n' 'K=$(id)'
reject $'A=1 \n' 'a trailing space'
reject $'export A=1\n' 'export A=1'
reject $'A="v"\n' 'A="v"'
reject $'A=\'v\'\n' "A='v'"
reject $'A=v # c\n' 'an inline comment'
reject $'A=v#c\n' 'a # in a value'
reject $'A=`id`\n' 'a backtick'
reject $'A=a\\b\n' 'a backslash'
reject $'\xc3\x84=1\n' 'a non-ASCII key'
load $'A=1\r\nB=2\r\n'
[[ $rc == 0 && $out == *$'A=1\nB=2'* && $out != *$'\r'* ]] || fail "CRLF layer: rc=$rc out=$(cat -A <<<"$out")"
load $'\xef\xbb\xbfA=1\nB=2\n'
[[ $rc == 0 && $out == *$'A=1\nB=2'* ]] || fail "BOM layer lost its first key: rc=$rc out=$out err=$err"
load $'A=1\nA=2\n'
[[ $rc == 0 && $out == A=2 ]] || fail "last occurrence must win: rc=$rc out=$out"
load 'A=1'
[[ $rc == 0 && $out == A=1 ]] || fail "a last line without newline was dropped: rc=$rc out=$out"
# An invalid later layer exports nothing, the valid defaults layer before it included, and env.sh fails closed on it.
printf 'A=1\nB=x y\n' >"$t/priv/settings.env"
# shellcheck disable=SC2016 # the inner bash expands them
got=$(env -u PHONE_TAILNET_IP MY_VECTOR_OVERLAY_DIR="$t/priv" bash -c '. "$0/scripts/lib/settings.sh"; A=orig; settings_load; echo "$? $A ${PHONE_TAILNET_IP-unset}"' "$dir" 2>/dev/null)
[[ $got == "1 orig unset" ]] || fail "an invalid layer half-loaded the environment: want '1 orig unset', got '$got'"
printf 'ROBOT_KEY=%s\nROBOT_ESN=0000abcd\nROBOT_SERVER=http://localhost:1\nROBOT_IP=10.0.0.9\n' "$t/key" >"$t/full.env"
rc=0; out=$(MY_VECTOR_OVERLAY_DIR=$t/priv envsh "$t/full.env" 2>&1) || rc=$?
[[ $rc == 2 && $out == "settings: $t/priv/settings.env:2: invalid line" ]] || fail "env.sh must exit 2 on an invalid layer, got rc=$rc: $out"
((nbad == 0)) || exit 1
echo "settings OK: layer precedence, overlay dir resolution (env/pointer file/none), robot.env override, env.sh skips public defaults, parser contract (CRLF/BOM/rejects/last-wins/no exec)"
