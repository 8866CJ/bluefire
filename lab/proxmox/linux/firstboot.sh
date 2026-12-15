#!/bin/bash
# bf-firstboot: runs once, at the first boot of a Linux TEMPLATE from its installed disk (the installer copied
# this folder to /root/bf-setup and enabled bf-firstboot.service). Same for every distro and installer:
# guest agent, SSH server (stock settings: scenarios plant and score them), autologin for the student, the
# bf-launch build launcher. Powers off when done; Complete-PveLinuxTemplate then checks it through the agent.
exec >>/var/log/bf-firstboot.log 2>&1
set -x
U=student
export DEBIAN_FRONTEND=noninteractive
apt_() { apt-get -q -y -o DPkg::Lock::Timeout=1200 -o Dpkg::Options::=--force-confold "$@"; }

# The network can take a while after the first boot (NetworkManager, DHCP on VLAN 50).
for i in $(seq 90); do getent hosts deb.debian.org >/dev/null && break; sleep 5; done
apt_ update
apt_ install qemu-guest-agent openssh-server || { echo 'BF-FIRSTBOOT-FAILED: apt install'; exit 1; }
systemctl start qemu-guest-agent || true

# Autologin for the student: CyberPatriot images boot to the desktop, and the engine's notifications need a session.
# Kept in its own file where the distro allows it, so scenario checks on the main config never see it.
if [ -d /etc/lightdm ]; then
  mkdir -p /etc/lightdm/lightdm.conf.d
  printf '[Seat:*]\nautologin-user=%s\nautologin-user-timeout=0\n' "$U" > /etc/lightdm/lightdm.conf.d/50-bf-autologin.conf
fi
for f in /etc/gdm3/custom.conf /etc/gdm3/daemon.conf; do
  [ -f "$f" ] || continue
  sed -i '/^\s*#\?\s*AutomaticLogin\(Enable\)\?\s*=/d' "$f"
  sed -i "s/^\[daemon\]\s*$/[daemon]\nAutomaticLoginEnable=true\nAutomaticLogin=$U/" "$f"
  break
done
# No first-login wizard on the practice desktop.
H=$(getent passwd "$U" | cut -d: -f6)
if [ -n "$H" ]; then
  install -d -o "$U" -g "$U" "$H/.config"
  echo yes > "$H/.config/gnome-initial-setup-done"; chown "$U:$U" "$H/.config/gnome-initial-setup-done"
fi

# The build launcher: at every boot, if the Bluefire tools CD is attached, run its run.sh.
install -m 0755 /root/bf-setup/bf-launch /usr/local/sbin/bf-launch
install -m 0644 /root/bf-setup/bf-launch.service /etc/systemd/system/bf-launch.service
systemctl daemon-reload
systemctl enable bf-launch.service

systemctl disable bf-firstboot.service
rm -f /etc/systemd/system/bf-firstboot.service
rm -rf /root/bf-setup
echo BF-FIRSTBOOT-DONE
# --no-block: queued after this unit ends; -i: a logind inhibitor (desktop starting up) must not veto it.
systemctl -i --no-block poweroff || poweroff -f
