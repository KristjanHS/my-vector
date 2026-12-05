#!/usr/bin/env bash
# Args: DIR. go vet + staticcheck 2024.1.1 on fork Go in DIR/chipper; upstream rows are dropped. SKIP without staticcheck.
# Install: go install honnef.co/go/tools/cmd/staticcheck@2024.1.1 (the last release that builds with go 1.22)
set -euo pipefail
cd "$1/chipper"
mapfile -t pkgs < <(grep -rl --include='fork_*.go' -e '' pkg | xargs -r -n1 dirname | sort -u | sed 's|^|./|')
pkgs+=(./pkg/myvector/...)
go vet -tags nolibopusfile "${pkgs[@]}"
sc=$(command -v staticcheck || echo "$(go env GOPATH)/bin/staticcheck")
[[ -x $sc ]] || { echo "SKIP: golint: go vet OK, no staticcheck"; exit 0; }
out=$("$sc" -tags nolibopusfile -checks all,-ST1000,-ST1003,-ST1005,-ST1020,-ST1021,-ST1022 "${pkgs[@]}" 2>&1) || true
grep -E '^-: |could not|pkg/myvector/|/fork_[^/]*\.go' <<<"$out" >&2 && exit 1
echo "golint OK: ${#pkgs[@]} package patterns"
