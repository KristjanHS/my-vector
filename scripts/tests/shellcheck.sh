#!/usr/bin/env bash
# Args: FILE…. Runs `shellcheck -x -S warning` over check.sh's shell files (.shellcheckrc at the root). SKIP without shellcheck.
set -euo pipefail
command -v shellcheck >/dev/null || { echo "SKIP: shellcheck: not installed"; exit 0; }
shellcheck -x -S warning "$@"
echo "shellcheck OK: $# files"
