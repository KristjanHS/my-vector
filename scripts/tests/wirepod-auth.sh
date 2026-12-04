#!/usr/bin/env bash
# scripts/lib/wirepod-auth.sh (webui-auth D3): wp_auth from the header file, SETUP exit 2 without it, and the script callers
# send it — llm.sh through a fake curl, quiet.sh with and without the file, every wire-pod curl line carries "${wp_auth[@]}".
set -euo pipefail
dir=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
die() { echo "FAIL: wirepod-auth: $*"; exit 1; }
printf 'Authorization: Bearer test-token\n' >"$t/h"

got=$(WIREPOD_AUTH_HEADER=$t/h bash -c '. "$1"; wp_auth_require; printf "%s|" "${wp_auth[@]}"' _ "$dir/scripts/lib/wirepod-auth.sh")
[[ $got == "-H|@$t/h|" ]] || die "header file present: wp_auth = '$got', want '-H|@$t/h|'"
rc=0; out=$(WIREPOD_AUTH_HEADER=$t/missing bash -c '. "$1"; wp_auth_require; echo PAST' _ "$dir/scripts/lib/wirepod-auth.sh" 2>&1) || rc=$?
[[ $rc == 2 && $out == "SETUP: no readable $t/missing"* && $out != *PAST* ]] || die "header file missing: want exit 2 + SETUP, got $rc: $out"

# llm.sh show reaches wire-pod through a fake curl that logs its arguments
mkdir -p "$t/bin"
printf '#!/bin/sh\necho "curl $*" >>"%s/curl.log"\necho "{\\"key\\": \\"\\"}"\n' "$t" >"$t/bin/curl"; chmod +x "$t/bin/curl"
PATH="$t/bin:$PATH" WIREPOD_AUTH_HEADER=$t/h LLM_KEYS=/nonexistent bash "$dir/scripts/llm.sh" show >/dev/null ||
  die "llm.sh show failed under the fake curl"
grep -q "/api/get_kg_api" "$t/curl.log" || die "llm.sh show never called get_kg_api: $(cat "$t/curl.log")"
grep -v -- "-H @$t/h" "$t/curl.log" | grep -q . && die "llm.sh curl without the auth header: $(cat "$t/curl.log")"
rc=0; out=$(PATH="$t/bin:$PATH" WIREPOD_AUTH_HEADER=$t/missing LLM_KEYS=/nonexistent bash "$dir/scripts/llm.sh" show 2>&1) || rc=$?
[[ $rc == 2 && $out == SETUP:* ]] || die "llm.sh show without the header file: want exit 2 + SETUP, got $rc: $out"

# llm.sh backup fills the masked key (webui-auth DK) from wire-pod's apiConfig.json
mkdir -p "$t/bin2" "$t/work"
printf '#!/bin/sh\necho "{\\"key\\": \\"********\\", \\"model\\": \\"m\\"}"\n' >"$t/bin2/curl"; chmod +x "$t/bin2/curl"
printf '{"knowledge": {"key": "kg-SECRET"}}\n' >"$t/apiConfig.json"
out=$(PATH="$t/bin2:$PATH" WIREPOD_AUTH_HEADER=$t/h WIREPOD_API_CONFIG=$t/apiConfig.json LLM_WORK=$t/work LLM_KEYS=/nonexistent \
  bash "$dir/scripts/llm.sh" backup) || die "llm.sh backup failed: $out"
grep -q '"key": "kg-SECRET"' "${out#saved }" || die "llm.sh backup kept the masked key: $(cat "${out#saved }")"

# quiet.sh: header sent when present, bare (never exit 2) when missing — the lock-file fallback stays
: >"$t/curl.log"
PATH="$t/bin:$PATH" WIREPOD_AUTH_HEADER=$t/h MYVECTOR_QUIET_FILE=$t/q bash "$dir/robot/quiet/quiet.sh" off >/dev/null 2>&1 || true
grep -q -- "-H @$t/h .*myvector/quiet" "$t/curl.log" || die "quiet.sh off without the auth header: $(cat "$t/curl.log")"
: >"$t/curl.log"
rc=0; PATH="$t/bin:$PATH" WIREPOD_AUTH_HEADER=$t/missing MYVECTOR_QUIET_FILE=$t/q bash "$dir/robot/quiet/quiet.sh" off >/dev/null 2>&1 || rc=$?
[[ $rc == 0 ]] || die "quiet.sh off without the header file: want exit 0, got $rc"
grep -q "myvector/quiet" "$t/curl.log" && ! grep -q -- "-H @" "$t/curl.log" || die "quiet.sh without the header file: $(cat "$t/curl.log")"

# every curl line that targets wire-pod's web API carries the header (comments excluded)
mapfile -t callers < <(cd "$dir" && find scripts robot -name '*.sh' -not -path '*/tests/*' -not -path 'robot/work/*' -not -path 'robot/ota/*' -not -path 'robot/backup/*' | sort)
((${#callers[@]} > 20)) || die "caller scan found only ${#callers[@]} scripts"
bare=$(cd "$dir" && grep -nE 'curl[^|]*(\$WEB|\$server|\$api|\$url|\$A/|:8080)' "${callers[@]}" | grep -vE '^[^:]+:[0-9]+:[[:space:]]*#' | grep -v 'wp_auth' || true)
[[ -z $bare ]] || die "wire-pod curl without \"\${wp_auth[@]}\":"$'\n'"$bare"
echo "wirepod-auth OK: helper, llm.sh, quiet.sh; ${#callers[@]} scripts' wire-pod curls carry the header"
