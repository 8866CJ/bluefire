#!/bin/sh
# Reference fix script for scenarios/ubuntu2204-easy.yaml (any seed).
# Also a sample input for `bluefire coverage`.
#
# It deletes accounts and files, so it refuses to run anywhere except a
# Bluefire practice VM/container (marked by /etc/bluefire-practice-vm).
set -u
[ -e /etc/bluefire-practice-vm ] || { echo "not a Bluefire practice machine; refusing to run" >&2; exit 1; }

AUTH="kestrel orla tobias mina pavel"
ADMINS="kestrel orla"

for u in $(awk -F: '$3>=1000 && $3<60000 {print $1}' /etc/passwd); do
  case " $AUTH " in *" $u "*) ;; *) deluser --quiet --remove-home "$u" 2>/dev/null || userdel -f "$u" ;; esac
done
for u in $(getent group sudo | cut -d: -f4 | tr , ' '); do
  case " $ADMINS " in *" $u "*) ;; *) gpasswd -d "$u" sudo ;; esac
done

sed -i -E 's/^\s*PermitRootLogin\s.*/PermitRootLogin no/; s/^\s*PermitEmptyPasswords\s.*/PermitEmptyPasswords no/' /etc/ssh/sshd_config
systemctl reload ssh 2>/dev/null || true
sed -i -E 's/^PASS_MAX_DAYS.*/PASS_MAX_DAYS\t90/' /etc/login.defs
sed -i -E 's/^\s*net\.ipv4\.tcp_syncookies.*/net.ipv4.tcp_syncookies = 1/' /etc/sysctl.conf
sysctl -w net.ipv4.tcp_syncookies=1 2>/dev/null || true
ufw --force enable
apt-get -y -q purge hydra >/dev/null 2>&1
systemctl disable --now vsftpd 2>/dev/null

for h in /home/tobias /home/mina /home/pavel /home/orla /home/kestrel; do
  find "$h" -xdev -type f \( -name '*.mp3' -o -name '*.mp4' \) -exec unlink {} \;
done
unlink /home/kestrel/Documents/logins.txt 2>/dev/null
exit 0
