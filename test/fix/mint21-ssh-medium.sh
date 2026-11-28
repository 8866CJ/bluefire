#!/bin/sh
# Reference fix script for scenarios/mint21-ssh-medium.yaml (any seed).
set -u
YOU=marlow; ADMINS="marlow odalys"; AUTH="$ADMINS jericho pilar anselm yusra"
. "$(dirname "$0")/lib.sh"

# Forensics first: which unlisted account is in an administrative group?
for u in $(getent group sudo | cut -d: -f4 | tr , ' '); do
  case " $AUTH " in *" $u "*) ;; *) answer 1 "$u" ;; esac
done

remove_unauthorized_users
fix_admins
set_password pilar 'Lantern!Estuary62'
chage -d 0 anselm
usermod -s /usr/sbin/nologin games

sshd PermitRootLogin no; sshd PermitEmptyPasswords no; sshd X11Forwarding no; sshd MaxAuthTries 4; sshd LoginGraceTime 60
drop_lines 'backup@relay' /root/.ssh/authorized_keys
systemctl reload ssh 2>/dev/null || true

kv /etc/lightdm/lightdm.conf allow-guest false
kv /etc/lightdm/lightdm.conf greeter-hide-users true
mkdir -p /etc/firefox/policies
cat > /etc/firefox/policies/policies.json <<'JSON'
{"policies": {"PopupBlocking": {"Default": true}, "PasswordManagerEnabled": false}}
JSON

pam_remember; pwq minlen 12; enable_faillock
ufw --force enable >/dev/null
sysctl_set net.ipv4.tcp_syncookies 1
sysctl_set net.ipv4.conf.all.log_martians 1
chmod 640 /etc/shadow
drop_lines 'nc -lk' /etc/bash.bashrc
purge bsdgames john
systemctl disable --now avahi-daemon.socket avahi-daemon.service >/dev/null 2>&1
remove_media_in_homes
unlink /home/yusra/Documents/driver-records.csv 2>/dev/null
exit 0
