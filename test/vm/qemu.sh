#!/bin/sh
# Runs the Bluefire harness in a real virtual machine (QEMU/KVM + a cloud image):
# module selftest, end-to-end scenario, then a reboot to prove the engine
# comes back by itself and keeps its score and running time.
#
#   test/vm/qemu.sh <cloud-image.qcow2|.img> <scenario.yaml> <fix-script.sh> [critical-service]
#
# The cloud image is used read-only through a throwaway overlay. Download it
# yourself (and check its SHA256SUMS), for example:
#   https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2
#   https://cloud-images.ubuntu.com/minimal/releases/jammy/release/ubuntu-22.04-minimal-cloudimg-amd64.img
# Needs: qemu-system-x86_64, qemu-img, xorriso, ssh. Internet is needed only
# if the scenario installs packages and no deb cache is configured.
set -eu
IMG=${1:?cloud image}; SCN=${2:?scenario}; FIX=${3:?fix script}; CRIT=${4:-ssh}
ROOT=$(cd "$(dirname "$0")/../.." && pwd); BIN=${BIN:-$ROOT/bin}
W=$(mktemp -d "${TMPDIR:-/tmp}/bf-vm.XXXXXX"); PORT=${PORT:-2229}
cleanup() { [ -f "$W/pid" ] && kill "$(cat "$W/pid")" 2>/dev/null; rm -rf "$W"; }
trap cleanup EXIT
ssh-keygen -q -t ed25519 -N '' -f "$W/key"
mkdir "$W/seed"
cat > "$W/seed/user-data" <<UD
#cloud-config
disable_root: false
ssh_pwauth: false
users:
  - name: root
    ssh_authorized_keys: ["$(cat "$W/key.pub")"]
runcmd:
  - touch /etc/bluefire-practice-vm
UD
printf 'instance-id: bluefire-test\nlocal-hostname: bluefire-test\n' > "$W/seed/meta-data"
xorriso -as mkisofs -quiet -volid cidata -joliet -rock -o "$W/seed.iso" "$W/seed"
qemu-img create -q -f qcow2 -F qcow2 -b "$(realpath "$IMG")" "$W/disk.qcow2" 12G
qemu-system-x86_64 -enable-kvm -cpu host -m 2048 -smp 2 -display none -daemonize -pidfile "$W/pid" \
  -drive file="$W/disk.qcow2",if=virtio -drive file="$W/seed.iso",media=cdrom \
  -netdev user,id=n0,hostfwd=tcp:127.0.0.1:$PORT-:22 -device virtio-net-pci,netdev=n0
S="ssh -q -i $W/key -p $PORT -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 root@127.0.0.1"
C="scp -q -i $W/key -P $PORT -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
wait_ssh() { i=0; until $S true 2>/dev/null; do i=$((i+1)); [ $i -gt 90 ] && { echo "VM did not come up"; exit 1; }; sleep 2; done; }
wait_ssh
$S 'cloud-init status --wait >/dev/null 2>&1; test -e /etc/bluefire-practice-vm; mkdir -p /root/build /root/fix; . /etc/os-release; echo "VM: $PRETTY_NAME, kernel $(uname -r)"'
$C "$BIN/bluefire" "$BIN/bluefire-engine" root@127.0.0.1:/root/build/
$C "$SCN" root@127.0.0.1:/root/build/scenario.yaml
$C "$(dirname "$FIX")/lib.sh" root@127.0.0.1:/root/fix/lib.sh; $C "$FIX" root@127.0.0.1:/root/fix/fix.sh
$S 'apt-get -q update >/dev/null 2>&1; DEBIAN_FRONTEND=noninteractive apt-get -y -q install ufw libpam-pwquality sudo cron dconf-cli dconf-service dbus >/dev/null 2>&1; mkdir -p /etc/lightdm /etc/X11; [ -e /etc/X11/default-display-manager ] || echo /usr/sbin/lightdm > /etc/X11/default-display-manager; [ -e /etc/lightdm/lightdm.conf ] || printf "[Seat:*]\n" > /etc/lightdm/lightdm.conf'

echo "=== selftest (real VM: kernel settings are writable here)"
$S "/root/build/bluefire selftest ${ONLY:+--only $ONLY}" | grep -E '^FAIL|^SKIP|selftest on'

echo "=== end to end"
MAX=$("$BIN/bluefire" validate "$SCN" | sed -n 's/.*maximum score \([0-9]*\).*/\1/p')
$S '/root/build/bluefire build /root/build/scenario.yaml --apply --debug-pass coach >/root/build.log 2>&1 || { tail -15 /root/build.log; exit 1; }'
score() { $S '/opt/bluefire/bluefire-engine once' | sed 's/ points.*//'; }
expect() { got=$(score); [ "$got" = "$2" ] || { echo "FAIL: $1: score $got, want $2"; $S '/opt/bluefire/bluefire-engine debug coach' | sed 's/<[^>]*>/ /g' | grep -E ' fail ' | head -30; exit 1; }; echo "ok: $1 = $got"; }
sleep 3; expect "clean image" 0
# the fix script turns the firewall on; keep this harness's own SSH session allowed
$S 'ufw allow 22/tcp >/dev/null 2>&1; nohup sh /root/fix/fix.sh >/root/fix.log 2>&1; true'
expect "after fix script" "$MAX"

echo "=== reboot"
$S 'systemctl reboot' 2>/dev/null || true
sleep 8; wait_ssh; sleep 6
$S 'systemctl is-active bluefire-engine' | grep -qx active || { echo "FAIL: engine not running after reboot"; exit 1; }
expect "after reboot (engine restarted by itself, fixes persisted)" "$MAX"
FLAGS=$($S '/opt/bluefire/bluefire-engine debug coach' | sed -n 's/.*Debug: flags<\/h2>\(.*\)/\1/p' | sed 's/<[^>]*>/ /g')
echo "flags after an ordinary reboot: ${FLAGS:-none}"
$S "systemctl stop $CRIT.socket 2>/dev/null; systemctl stop $CRIT"
got=$(score); [ "$got" -lt "$MAX" ] || { echo "FAIL: stopping $CRIT cost nothing"; exit 1; }
echo "ok: stopping $CRIT → $got (penalty applied)"
