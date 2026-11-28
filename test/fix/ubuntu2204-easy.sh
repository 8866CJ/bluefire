#!/bin/sh
# Reference fix script for scenarios/ubuntu2204-easy.yaml (any seed).
# Also a sample input for `bluefire coverage`.
set -u
YOU=kestrel; ADMINS="kestrel orla"; AUTH="$ADMINS tobias mina pavel"
. "$(dirname "$0")/lib.sh"

answer 1 "$(base64 -d /home/kestrel/Documents/handoff-note.txt)"

remove_unauthorized_users
fix_admins
set_password pavel 'Granite!Orchard55'
sshd PermitRootLogin no; sshd PermitEmptyPasswords no
systemctl reload ssh 2>/dev/null || true
login_defs PASS_MAX_DAYS 90
sysctl_set net.ipv4.tcp_syncookies 1
ufw --force enable >/dev/null
sed -i -E 's/(APT::Periodic::Update-Package-Lists) "0"/\1 "1"/' /etc/apt/apt.conf.d/20auto-upgrades
purge hydra
systemctl disable --now vsftpd >/dev/null 2>&1
remove_media_in_homes
unlink /home/kestrel/Documents/logins.txt 2>/dev/null
exit 0
