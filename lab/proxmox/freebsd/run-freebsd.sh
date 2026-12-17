#!/usr/local/bin/bash
# Tools CD entry point on a FreeBSD practice clone (the FreeBSD counterpart of linux/run.sh). Started at boot by the
# template's launcher (root) when this CD (label BFTOOLS, mounted at /var/run/bftools) is attached. Reads the scenario
# CD (label BFSCEN), builds, removes every trace and leaves the VM running: the Proxmox host checks the build through
# the guest agent, then shuts it down.
# On any failure it leaves the VM running and "BF-FAILED: <why>" in /var/log/bf-build.log.
LOG=/var/log/bf-build.log
exec >>"$LOG" 2>&1
echo "== bf-build $(date -Iseconds)"
TOOLS=$(cd "$(dirname "$0")" && pwd)
S=/var/run/bfscen
SECRET=/var/run/bfsecret
fail() { echo "BF-FAILED: $*"; mkdir -p /var/lib/bluefire; echo '{"stage":"failed"}' >/var/lib/bluefire/status.json; exit 1; }   # status.json: see lab/proxmox/STATUS.md

dev=/dev/iso9660/BFSCEN
[ -e "$dev" ] || fail 'no scenario CD (label BFSCEN) attached'
mkdir -p $S
mount -p | awk '{print $2}' | grep -qx "$S" || mount_cd9660 "$dev" $S || fail "cannot mount the scenario CD $dev"
# meta.env: SEED, BF_HOSTNAME (written by the scenario ISO builder); pass.txt: the coach debug passphrase.
. $S/meta.env || fail 'no meta.env on the scenario CD'

# The clone's own name (now and in rc.conf; no reboot needed).
if [ -n "$BF_HOSTNAME" ] && [ "$(hostname)" != "$BF_HOSTNAME" ]; then
  old=$(hostname); hostname "$BF_HOSTNAME"; sysrc hostname="$BF_HOSTNAME" >/dev/null
  echo "renamed $old -> $BF_HOSTNAME"
fi

# A periodic run or a pkg started by hand holds pkg's database lock and breaks the build's package installs.
for i in $(seq 120); do pgrep -q -x pkg || break; sleep 5; done

touch /etc/bluefire-practice-vm
rm -rf /root/bf; mkdir -p /root/bf
cp "$TOOLS/bluefire" "$TOOLS/bluefire-engine" /root/bf/ && chmod 0755 /root/bf/bluefire /root/bf/bluefire-engine || fail 'cannot copy the bluefire binaries'
cp $S/scenario.yaml /root/bf/ || fail 'no scenario.yaml on the scenario CD'
# Scenarios use packages: {pkg_cache: ./pkgs} (relative to /root/bf/scenario.yaml); /root/bf is deleted after the build.
[ -d "$TOOLS/pkgs" ] && cp -R "$TOOLS/pkgs" /root/bf/
# The debug passphrase stays in memory only (the Linux script uses /dev/shm).
mkdir -p $SECRET && mount -t tmpfs -o size=1m,mode=0700 tmpfs $SECRET || fail 'cannot mount a tmpfs for the passphrase'
install -m 0600 $S/pass.txt $SECRET/bfpass || fail 'no pass.txt on the scenario CD'
cd /root/bf
./bluefire build scenario.yaml --seed "$SEED" --apply --debug-pass-file $SECRET/bfpass
rc=$?
cd /
rm -rf /root/bf
rm -f $SECRET/bfpass; umount $SECRET 2>/dev/null; rmdir $SECRET 2>/dev/null
[ $rc -eq 0 ] || fail "bluefire build exited with $rc (it reverted itself; see above)"

# Clean up: the launcher (its absence is what tells the host the build finished), the scenario CD's mount, this log.
# Not shell histories: bluefire build clears them itself and then plants forensics evidence again (another account's
# shell history); clearing them here erased it. The launcher names below are the template's (bf_launch rc.d script + /usr/local/sbin/bf-launch).
sysrc -x bf_launch_enable >/dev/null 2>&1
rm -f /usr/local/etc/rc.d/bf_launch /usr/local/sbin/bf-launch
umount $S 2>/dev/null; rmdir $S 2>/dev/null
echo 'BF-BUILD-DONE'
rm -f "$LOG"
exit 0
