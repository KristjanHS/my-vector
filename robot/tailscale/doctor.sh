#!/usr/bin/env bash
# Why the PC cannot reach the robot over the tailnet: one verdict line. The robot is asked over the LAN (ROBOT_LAN_IP; netguard takes ssh from PC_LAN_IP only).
# Usage: robot/tailscale/doctor.sh [--brief | --heal]   --brief: the caller's tailnet ssh just failed (wifi.sh, inside wire-pod's 20 s), so that
# check is skipped; --heal: restart TS_UNIT over the LAN. Exit 0 = tailnet ssh works (after the heal, with --heal), 1 = a FAIL verdict, 2 = SETUP.
set -uo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=robot/env.sh
silent=1 # robot sound lock: makes no robot sound
. "$here/../env.sh"
ssh_owner_known_hosts
mode=${1:-} lan=${ROBOT_LAN_IP:-} unit=myvector-tailscaled
[[ $mode == "" || $mode == --brief || $mode == --heal ]] || { echo "usage: doctor.sh [--brief | --heal]" >&2; exit 2; }
# ssh keeps the first value of an option: the short timeout goes before ssh_opts / ssh_base.
ts() { ssh -o ConnectTimeout=4 "${ssh_opts[@]}" "root@$ip" true </dev/null >/dev/null 2>&1; }
lssh() { ssh -o ConnectTimeout=3 -o ControlPath=none "${ssh_opts[@]}" "root@$lan" "$@" </dev/null 2>/dev/null; }
fail() { echo "FAIL: $*"; exit 1; }
[[ $mode == --brief ]] || ! ts || { echo "ok: the tailnet path to Vector works"; exit 0; }
[[ -n $lan ]] || fail "no tailnet ssh to Vector, and ROBOT_LAN_IP is unset: cannot ask him over the LAN"
# cm / tm: start of connmand / tailscaled on the robot's monotonic clock; crash: connmand's newest abort in the kept log (robot/logkeep), any age.
# shellcheck disable=SC2016 # expands on the robot
probe='u='"$unit"'; m() { systemctl show "$1" -p ExecMainStartTimestampMonotonic | cut -d= -f2; }
if ip -o link show tailscale0 2>/dev/null | grep -q "[<,]UP[,>]" && ip -o -4 addr show tailscale0 | grep -q inet; then i=up; else i=down; fi
echo "$(systemctl is-active $u) $i $(m connman) $(m $u)"
systemctl show connman -p ExecMainStartTimestamp | cut -d= -f2
grep -h "connmand.*Aborting" /data/log/keep/messages 2>/dev/null | tail -n 1 | cut -c1-14'
if ! out=$(lssh "$probe"); then
  ping -c 1 -W 1 "$lan" >/dev/null 2>&1 && fail "Vector answers ping on the LAN but takes no ssh there (this PC is not on PC_LAN_IP?)"
  fail "Vector answers on neither the tailnet nor the LAN: off, out of range, or on another network"
fi
read -r active iface cm tm <<<"${out%%$'\n'*}"
{ read -r _; read -r cstart; read -r crash; } <<<"$out" || :
heal="; fix: robot/tailscale/doctor.sh --heal"
if [[ $active != active ]]; then why="tailscaled is not running on Vector ($active)"
elif [[ $iface == up ]]; then fail "tailscale0 is up on Vector, yet tailnet ssh fails: check 'tailscale status' on this PC"
elif [[ $cm =~ ^[0-9]+$ && $tm =~ ^[0-9]+$ ]] && ((cm > tm)); then
  why="tunnel down: connman restarted on Vector ($cstart) and switched tailscale0 off${crash:+; newest connmand abort in the kept log: $crash}"
else why="tunnel down: tailscale0 is down on Vector, and connman has not started since tailscaled did"
fi
[[ $mode == --heal ]] || fail "$why$heal"
echo "was: $why"
lssh "systemctl restart $unit" || fail "restart of $unit over the LAN failed"
for _ in 1 2 3 4 5 6; do ts && { echo "ok: healed, the tailnet path to Vector works"; exit 0; }; sleep 2; done
fail "$unit restarted, but tailnet ssh still fails"
