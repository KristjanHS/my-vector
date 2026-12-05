#!/usr/bin/env bash
# Args: DIR. go vet + staticcheck 2024.1.1 + gocognit on fork Go in DIR/chipper; upstream rows are dropped. SKIP when staticcheck or gocognit cannot run.
# Install: go install honnef.co/go/tools/cmd/staticcheck@2024.1.1 (the last release that builds with go 1.22)
set -euo pipefail
cd "$1/chipper"
mapfile -t pkgs < <(grep -rl --include='fork_*.go' -e '' pkg | xargs -r -n1 dirname | sort -u | sed 's|^|./|')
pkgs+=(./pkg/myvector/...)
go vet -tags nolibopusfile "${pkgs[@]}"
# gocognit: fork production functions over 25 fail; the probe dirs below and tests are not scored (ai-debt-sweep R1, R6)
probes='chainprobe|fakebot|followupjudge|followupprobe|listenprobe|memoryprobe|routeprobe|searchbench|visionbench|voiceprobe'
cog=(go run github.com/uudashr/gocognit/cmd/gocognit@v1.2.0)
empty=$(mktemp -d); cogrun=1; "${cog[@]}" -over 25 "$empty" >/dev/null 2>&1 || cogrun=0
rmdir "$empty"
mapfile -t prod < <({ find pkg/myvector -name '*.go'; find pkg -name 'fork_*.go' -not -path 'pkg/myvector/*'; } | grep -v '_test\.go$' | grep -vE "^pkg/myvector/($probes)/" | sort)
over=; ((!cogrun)) || over=$("${cog[@]}" -over 25 "${prod[@]}" 2>&1 | grep -vx 'exit status 1' || true)
if [[ -n $over ]]; then echo "gocognit over 25:" >&2; echo "$over" >&2; exit 1; fi
sc=$(command -v staticcheck || echo "$(go env GOPATH)/bin/staticcheck")
[[ -x $sc ]] || { echo "SKIP: golint: go vet OK, no staticcheck (gocognit ran: $cogrun)"; exit 0; }
rc=0; out=$("$sc" -tags nolibopusfile -checks all,-ST1000,-ST1003,-ST1005,-ST1020,-ST1021,-ST1022 "${pkgs[@]}" 2>&1) || rc=$?
# fails on a fork row, on any line that is no file:line:col row (a crash, a usage error), and on an exit other than 0/1
bad=$({ grep -E '^[^ ]*(pkg/myvector/|/fork_[^/ ]*\.go:)' <<<"$out" || true; grep -vE '^[^ ]+\.go:[0-9]+:[0-9]+: |^$' <<<"$out" || true; })
if [[ -n $bad || $rc -gt 1 ]]; then echo "staticcheck exit $rc" >&2; echo "$bad" >&2; exit 1; fi
((cogrun)) || { echo "SKIP: golint: go vet + staticcheck OK, gocognit cannot run"; exit 0; }
echo "golint OK: ${#pkgs[@]} package patterns, ${#prod[@]} files under gocognit 25"
