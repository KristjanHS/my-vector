#!/usr/bin/env bash
# Static firmware checks (make check): series <-> *.patch <-> markers.tsv, smoke never drives the wheels,
# patches re-export byte-identical, each src marker is patch-specific, se_lib calls libm only via its bridge (S6), no DDL root in cloud/ with pod-trust (S7). --built adds bin markers in _build.
# Usage: check-static.sh [--built]   (env: VICTOR_SRC; default <main checkout>/robot/work/wire-os-victor)
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
die() { echo "FAIL: $*" >&2; exit 1; }
built=0
case ${1:-} in '') ;; --built) built=1 ;; *) die "unknown arg: $1 (only --built)" ;; esac

# S1: series lines are existing patches, every patch is in series once, manifest rows cover exactly the series.
check_series() {
  local feed dup f r p kind path marker extra
  feed=$(grep -v '^[[:space:]]*$' "$here/series") || die "cannot read $here/series (missing or empty)"
  mapfile -t series <<<"$feed"
  for p in "${series[@]}"; do [[ $p == *.patch && -f $here/$p ]] || die "series names a missing patch: $p"; done
  dup=$(printf '%s\n' "${series[@]}" | sort | uniq -d)
  [[ -z $dup ]] || die "series lists twice: $dup"
  for f in "$here"/*.patch; do
    grep -qxF "${f##*/}" <<<"$(printf '%s\n' "${series[@]}")" || die "${f##*/} is not in series"
  done
  feed=$(grep -v '^#' "$here/markers.tsv" | grep -v '^[[:space:]]*$') || die "cannot read $here/markers.tsv (missing or no rows)"
  mapfile -t rows <<<"$feed"
  for r in "${rows[@]}"; do
    IFS=$'\t' read -r p kind path marker extra <<<"$r"
    [[ -n $marker && -z ${extra:-} && $kind =~ ^(src|bin)$ && -n $path ]] || die "markers.tsv: bad row: $r"
    grep -qxF "$p" <<<"$(printf '%s\n' "${series[@]}")" || die "markers.tsv names a patch outside series: $p"
  done
  for p in "${series[@]}"; do
    grep -qF "$p"$'\tsrc\t' <<<"$(printf '%s\n' "${rows[@]}")" || die "markers.tsv has no src row for $p"
  done
  echo "series/manifest OK (${#series[@]} patches, ${#rows[@]} markers)"
}

# Every Conn use: fork_smoke.go .EventStream / .DisplayFaceImageRGB / .SayText; myvector/voice .ExternalAudioStreamPlayback / .SayText / .BehaviorControl (Control: same OVERRIDE_BEHAVIORS grant as Assume, no motion).
conn_ok() { # conn_ok <file> <method ERE>
  local n=0 l rest
  while IFS= read -r l; do
    n=$((n + 1))
    [[ ! $l =~ ^[[:space:]]*// ]] || continue
    rest=$l
    while [[ $rest =~ (^|[^[:alnum:]_])Conn(([^[:alnum:]_].*)?)$ ]]; do
      rest=${BASH_REMATCH[2]}
      [[ $rest =~ ^\.($2)([^[:alnum:]_]|$) ]] || die "S5: ${1##*/}:$n: Conn use other than .${2//|/\/.}: $l"
    done
  done <"$1"
}
# S5 allowlist (comment lines skipped). smoke.sh: each `sdk <name>` and api-sdk/<name> names a listed endpoint
# literally; sdk()'s own api-sdk/$1 is the one non-literal; cloud_intent only in intent(), whose calls pass my_vector_log_*.
smoke_sh_ok() { # smoke_sh_ok <smoke.sh>
  local sdk_ok tok url_re n=0 l def rest e
  sdk_ok='conn_test|get_battery|assume_behavior_control|release_behavior_control|move_head|fork_robot_state|fork_face|fork_caption|fork_say'
  tok='([^[:space:]);|&<>'\''`]*)' # one shell word, up to the next separator
  url_re='api-sdk(/[^?"'\''[:space:]]*)?(.*)'
  while IFS= read -r l; do
    n=$((n + 1))
    [[ ! $l =~ ^[[:space:]]*# ]] || continue
    def=; [[ ! $l =~ ^[[:space:]]*(sdk|intent)\(\) ]] || def=${BASH_REMATCH[1]}
    rest=$l
    while [[ $rest =~ (^|[^[:alnum:]_.-])sdk[[:space:]]+$tok(.*) ]]; do
      e=${BASH_REMATCH[2]} rest=${BASH_REMATCH[3]}
      [[ $e =~ ^($sdk_ok)$ ]] || die "S5: smoke.sh:$n: sdk endpoint '$e' not a listed literal: $l"
    done
    rest=$l
    while [[ $rest =~ (^|[^[:alnum:]_.-])intent[[:space:]]+$tok(.*) ]]; do
      e=${BASH_REMATCH[2]} rest=${BASH_REMATCH[3]}
      [[ $e =~ ^my_vector_log_[a-z_]+$ ]] || die "S5: smoke.sh:$n: intent '$e' is not my_vector_log_*: $l"
    done
    rest=$l
    while [[ $rest =~ $url_re ]]; do
      e=${BASH_REMATCH[1]#/} rest=${BASH_REMATCH[2]}
      [[ $e =~ ^($sdk_ok)$ || ($def == sdk && $e == '$1') ||
        ($def == intent && $e == cloud_intent && $l == *'api-sdk/cloud_intent?serial=$esn&intent=$1"'*) ]] ||
        die "S5: smoke.sh:$n: api-sdk endpoint '$e' not allowed here: $l"
    done
    [[ $l != *cloud_intent* || $def == intent ]] || die "S5: smoke.sh:$n: cloud_intent outside intent(): $l"
  done <"$1"
}
# S5: smoke + myvector/voice code (live "Test on Vector" demo too) must never command the wheels or the lift.
check_smoke() {
  local smoke=() voice_go=() f hits # fork_say speaks through myvector/voice
  for f in "$repo"/chipper/pkg/myvector/voice/*.go; do [[ ! -f $f || $f == *_test.go ]] || voice_go+=("$f"); done # -f: an unmatched glob stays literal
  for f in "$here/smoke.sh" "$repo/chipper/pkg/wirepod/sdkapp/fork_smoke.go"; do [[ ! -f $f ]] || smoke+=("$f"); done
  [[ ! -f $here/smoke.sh || (${#smoke[@]} == 2 && ${#voice_go[@]} -gt 0) ]] || die "smoke.sh present but fork_smoke.go or myvector/voice/*.go missing (S5 would skip it)"
  smoke+=("${voice_go[@]}")
  if ((${#smoke[@]})); then
    hits=$(grep -nE 'move_wheels|move_lift|DriveWheels|DriveStraight|MoveLift' "${smoke[@]}" || true)
    [[ -z $hits ]] || die "smoke code commands motion: $hits"
  fi
  if ((${#smoke[@]} >= 3)); then
    smoke_sh_ok "${smoke[0]}"
    conn_ok "${smoke[1]}" 'EventStream|DisplayFaceImageRGB|SayText'
    for f in "${voice_go[@]}"; do conn_ok "$f" 'ExternalAudioStreamPlayback|SayText|BehaviorControl'; done
  fi
  echo "smoke motion-free OK (${#smoke[@]} files; denylist + endpoint/method allowlist)"
}

# S2: *.patch + series are a byte-identical re-export of pin + series.
# S3: each src marker is in the patched tree and not at pin (so it proves that patch landed).
check_src() {
  local n=0 r p kind path marker
  tip=$(VICTOR_SRC=$src "$here/apply.sh" --check) || die "apply.sh --check"
  pin=$(sed -n 's/^pin=//p' "$here/apply.sh")
  echo "patch re-export OK (tip ${tip:0:12})"
  for r in "${rows[@]}"; do
    IFS=$'\t' read -r p kind path marker <<<"$r"
    [[ $kind == src ]] || continue
    grep -qF -- "$marker" <(git -C "$src" show "$tip:$path" 2>/dev/null) || die "$p: src marker not in $path: $marker"
    ! grep -qF -- "$marker" <(git -C "$src" show "$pin:$path" 2>/dev/null) || die "$p: src marker already at pin in $path: $marker"
    n=$((n + 1))
  done
  echo "src markers OK ($n)"
}

# S7 (T6): with a *pod-trust.patch in series, vic-cloud must not embed the DDL root anywhere under cloud/ at tip.
check_trust() {
  local rc=0
  grep -q 'pod-trust\.patch$' "$here/series" || return 0
  git -C "$src" grep -q escapepodRootPEM "$tip" -- cloud/ || rc=$?
  ((rc == 1)) || die "S7: $( ((rc == 0)) && echo "escapepodRootPEM still under cloud/ at tip" || echo "git grep exit $rc at tip")"
  echo "pod-trust: no escapepodRootPEM under cloud/ at tip"
}

# S6: the soft-float se_lib archive calls hard-float libm only through math_abi_bridge.o's pcs("aapcs") wrappers
# (a direct call passes floats in core registers; libm reads VFP ones: the vic-anim nrgainv.c:191 SeAssert).
# Float functions = the SDK's libm exports + libc's float classifiers (glibc keeps __isinff & co. in libc).
# Flagged: an undefined ref (U or w) to one of them, outside the bridge, that no archive member defines itself.
check_selib() {
  local se_a sysroot float_fns se_tmp se_syms unbridged
  se_a=3rd/signalEssence/v009/vicos-highres/platform/anki_victor_example/build/libsignalessence_softfp.a
  sysroot=$src/anki-deps/vicos-sdk/dist/6.0.0-r08/sysroot/usr/lib
  if [[ ! -f $sysroot/libm.so.6 || ! -f $sysroot/libc.so.6 ]]; then
    ((!built)) || die "S6: no SDK libm/libc at $sysroot"
    echo "SKIP: S6 (no SDK sysroot at $sysroot; the first build fetches it)"
    return 0
  fi
  dyn() { nm -D --defined-only "$1" 2>/dev/null | awk '{sub(/@.*/, "", $NF); print $NF}' || true; }
  float_fns=$({ dyn "$sysroot/libm.so.6"
    dyn "$sysroot/libc.so.6" | grep -E '^(__)?(isinf|isnan|finite|frexp|ldexp|modf|scalbn|copysign|signbit|fpclassify)[fl]?$' || true
  } | sort -u)
  grep -qx sin <<<"$float_fns" && grep -qx __isinff <<<"$float_fns" || die "S6: cannot read the SDK libm/libc exports (the check would pass vacuously)"
  se_tmp=$(mktemp)
  git -C "$src" show "$tip:$se_a" >"$se_tmp" || { rm -f "$se_tmp"; die "S6: cannot read $se_a at tip"; }
  se_syms=$(nm -A "$se_tmp" 2>/dev/null || true)
  rm -f "$se_tmp"
  grep -qE ':math_abi_bridge.o: *[0-9a-f]+ T ' <<<"$se_syms" || die "S6: nm cannot read $se_a, or it has no math_abi_bridge.o (the check would pass vacuously)"
  # nm -A rows: <archive>:<member>:[addr] <type> <name>
  unbridged=$(awk 'FILENAME == ARGV[1] {fn[$0] = 1; next}
    {split($1, f, ":"); t = $(NF-1); s = $NF}
    t ~ /^[TtWVDdBbRr]$/ {def[s] = 1}
    t ~ /^[Uw]$/ && f[2] != "math_abi_bridge.o" && (s in fn) {ref[f[2] ": " s] = s}
    END {for (r in ref) if (!(ref[r] in def)) print r}' <(printf '%s\n' "$float_fns") - <<<"$se_syms" | sort)
  [[ -z $unbridged ]] || die "S6: $se_a calls libm/libc float functions without a math_abi_bridge.o wrapper: $(echo $unbridged)"
  echo "se_lib math bridged OK ($(wc -l <<<"$float_fns") float functions)"
}

# bin_strings <file>: strings of it, UPX-unpacked first (vic-cloud ships packed), cached per file in $strs; prints the cache path.
bin_strings() {
  local s=$strs/${1//\//_} upx
  [[ -f $s ]] && { echo "$s"; return; }
  if grep -qaF 'This file is packed with the UPX executable packer' "$1"; then
    upx=$(ls "$src"/anki-deps/upx/dist/*/upx 2>/dev/null | head -1)
    [[ -x $upx ]] || die "${1#"$build"/} is UPX-packed and no upx under $src/anki-deps/upx"
    "$upx" -d -q -o "$s.bin" "$1" >/dev/null || die "upx -d ${1#"$build"/}"
    strings -a "$s.bin" >"$s"; rm -f "$s.bin"
  else strings -a "$1" >"$s"; fi
  echo "$s"
}
# S4: each bin marker is in the built file, and every patched JSON is copied into _build unchanged.
check_built() {
  local n=0 m=0 r p kind path marker s feed f
  build=$src/_build/vicos/Release
  mkdir -p "$main/robot/work"
  strs=$(mktemp -d "$main/robot/work/check-static.XXXXXX")
  trap 'rm -rf "$strs"' EXIT
  for r in "${rows[@]}"; do
    IFS=$'\t' read -r p kind path marker <<<"$r"
    [[ $kind == bin ]] || continue
    [[ -f $build/$path ]] || die "$p: not built: $build/$path"
    s=$(bin_strings "$build/$path") || exit 1
    grep -qF -- "$marker" "$s" || die "$p: bin marker not in $path: $marker"
    n=$((n + 1))
  done
  feed=$(git -C "$src" diff --name-only "$pin" "$tip") || die "git diff ${pin:0:12}..${tip:0:12} failed in $src"
  while read -r f; do
    [[ $f == *.json ]] || continue
    cmp -s <(git -C "$src" show "$tip:$f") "$build/data/assets/cozmo_$f" || die "stale in _build: $f"
    m=$((m + 1))
  done <<<"$feed"
  echo "built markers OK ($n), built JSON = patched ($m)"
}

check_series
check_smoke

# S-src: S2/S3 need the victor clone; never clone from a check.
main=$(dirname "$(git -C "$here" rev-parse --path-format=absolute --git-common-dir 2>/dev/null || echo "$repo/.git")")
src=${VICTOR_SRC:-$main/robot/work/wire-os-victor}
if [[ ! -d $src/.git ]]; then
  ((!built)) || die "--built needs the victor clone at $src"
  echo "SKIP: no victor clone at $src (patch re-export, src markers, S6 se_lib math)"; exit 0
fi
check_src
check_trust
check_selib
((built)) || exit 0
check_built
