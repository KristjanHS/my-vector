# shellcheck shell=bash
# fakemount_install <bindir>: writes <bindir>/mount (logs the call, flips $ETC_ROOT/proc/mounts rw/ro) and <bindir>/setsid (logs, then runs its args).
fakemount_install() {
  cat >"$1/mount" <<'EOF'
#!/bin/sh
echo "mount $*" >>"$ETC_ROOT/calls"
case $* in *remount,rw*) m=rw ;; *) m=ro ;; esac
echo "/dev/root / ext4 $m 0 0" >"$ETC_ROOT/proc/mounts"
EOF
  cat >"$1/setsid" <<'EOF'
#!/bin/sh
echo "setsid" >>"$ETC_ROOT/calls"
exec "$@"
EOF
  chmod +x "$1/mount" "$1/setsid"
}
