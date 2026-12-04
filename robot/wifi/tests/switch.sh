#!/usr/bin/env bash
# Host test of wifi.sh test|switch's address rule and reboot (make check): a fake ssh captures the remote script; no robot.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
die() { echo "FAIL: wifi switch test: $*" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"; : >"$t/key"
cat >"$t/bin/ssh" <<'EOF'
#!/usr/bin/env bash
printf '%s' "${@: -1}" >"$WIFI_TEST_OUT"; echo started
EOF
chmod +x "$t/bin/ssh"

# keep <ROBOT_IP> <wlan0 ip0> [roam]: render switch, then run its keep line as the robot would
keep() {
  printf 'ROBOT_ESN=00000000\nROBOT_IP=%s\nROBOT_SERVER=http://localhost:8080\nROBOT_KEY=%s\n' "$1" "$t/key" >"$t/env"
  PATH=$t/bin:$PATH ROBOT_ENV=$t/env WIFI_TEST_OUT=$t/script WIFI_ROAM=${3:-} \
    "$here/../wifi.sh" switch 6869 >/dev/null || die "wifi.sh switch exit $?"
  sh -n "$t/script" || die "rendered remote script: syntax error"
  local via; via=$(sed -nE 's/^mode=switch via=([^ ]*) .*/\1/p' "$t/script")
  ip0=$2 sh -c "via='$via'
$(grep '^keep=1;' "$t/script")
echo \$keep"
}
[[ $(keep 100.64.0.9 192.168.1.76) == 0 ]] || die "tailnet ROBOT_IP: address check still runs"
[[ $(keep 192.168.1.76 192.168.1.76) == 1 ]] || die "ROBOT_IP = wlan0 address: address check skipped"
[[ $(keep vector.ts.net 192.168.1.76) == 1 ]] || die "non-IPv4 ROBOT_IP: address check skipped"
[[ $(keep 100.64.0.9 192.168.1.76 1) == 1 ]] || die "roam: address check skipped"

# reboot: the detached remote reboot parses; the sound lock refuses it (exit 5) before any ssh
rm -f "$t/script"
out=$(PATH=$t/bin:$PATH ROBOT_ENV=$t/env WIFI_TEST_OUT=$t/script MYVECTOR_QUIET_FILE=$t/none "$here/../wifi.sh" reboot) ||
  die "wifi.sh reboot exit $?"
[[ $out == "ok: Vector is rebooting" ]] || die "reboot said: $out"
sh -n "$t/script" && grep -q 'setsid sh -c "sleep 1; /sbin/reboot"' "$t/script" || die "rendered reboot script"
rm -f "$t/script"; echo "$(($(date +%s) + 600)) - test" >"$t/quiet"; rc=0
PATH=$t/bin:$PATH ROBOT_ENV=$t/env WIFI_TEST_OUT=$t/script MYVECTOR_QUIET_FILE=$t/quiet "$here/../wifi.sh" reboot >/dev/null 2>&1 || rc=$?
[[ $rc == 5 && ! -e $t/script ]] || die "sound lock: reboot exit $rc (want 5, no ssh)"
echo "PASS: wifi switch address rule + reboot"
