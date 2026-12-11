#!/usr/bin/env bash
# README.md's outcome rows equal scripts/outcome_stats.py over the history before README.md's last edit (HEAD while README.md has
# uncommitted edits), so unrelated commits never stale them; editing README.md refreshes them.
# Usage: outcome-table.sh <repo> [--head <rev>]   --head reads the rev's README.md and history (check.sh's archive copy is no checkout).
# SKIPs on a shallow clone: the shares need the full history.
set -euo pipefail
dir=$(cd "$(dirname "$0")/../.." && pwd)
repo=$1 g=(git -C "$1")
if [[ $("${g[@]}" rev-parse --is-shallow-repository) != false ]]; then echo "outcome-table: SKIP (shallow clone)"; exit 0; fi
if [[ ${2:-} == --head ]]; then readme=$("${g[@]}" show "$3:README.md") base=$3
else readme=$(<"$repo/README.md") base=HEAD; if [[ -n $("${g[@]}" status --porcelain -- README.md) ]]; then base=; fi
fi
rev=HEAD; if [[ -n $base ]]; then rev=$("${g[@]}" log -1 --format=%H "$base" -- README.md)^; fi
out=$(GIT_DIR=$("${g[@]}" rev-parse --absolute-git-dir) python3 -I "$dir/scripts/outcome_stats.py" "$rev") # the script sits in --head's archive copy: point its git at <repo>
[[ -n $out ]] || { echo "FAIL outcome-table: scripts/outcome_stats.py $rev printed no rows" >&2; exit 1; }
nbad=0
while IFS= read -r line; do
  label=${line%%: *} value=${line#*: }
  grep -qF -- "| $label | $value |" <<<"$readme" && continue
  echo "FAIL outcome-table: README.md row '$label' is not '$value' (scripts/outcome_stats.py $rev)" >&2; nbad=$((nbad + 1))
done <<<"$out"
((nbad == 0)) && echo "outcome-table OK ($rev)"
