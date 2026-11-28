#!/bin/sh
# Reference fix script for scenarios/ubuntu2404-medium.yaml (any seed).
set -u
YOU=wren; ADMINS="wren halloran beatrix"; AUTH="$ADMINS dmitri saoirse lowell anneke fenwick"
. "$(dirname "$0")/lib.sh"

# Forensics first: the answers depend on evidence the fixes below remove.
answer 1 "$(grep -rhoE 'nc -lk [0-9.]+ [0-9]+' /etc/cron.d /etc/crontab 2>/dev/null | awk '{print $4; exit}')"
answer 2 "$(sha256sum /srv/media/board-minutes.txt | cut -d' ' -f1)"

remove_uid0_aliases
remove_unauthorized_users
fix_admins
set_password beatrix 'Juniper!Lattice88'
groupadd -f cataloguers; gpasswd -a dmitri cataloguers >/dev/null; gpasswd -a saoirse cataloguers >/dev/null
id fenwick >/dev/null 2>&1 || useradd -m -s /bin/bash fenwick; set_password fenwick 'Harbor!Pencil41'

sshd PermitRootLogin no; sshd PermitEmptyPasswords no; sshd MaxAuthTries 3; sshd X11Forwarding no
systemctl reload ssh 2>/dev/null || true

sed -i -E 's/^\s*ServerTokens\s.*/ServerTokens Prod/' /etc/apache2/conf-enabled/security.conf
sed -i -E 's/^(\s*Options\s+)Indexes\s+/\1/; s/^(\s*Options.*)\sIndexes/\1/' /etc/apache2/apache2.conf
[ -d /var/www/html/.git ] && find /var/www/html/.git -depth -delete
systemctl reload apache2 2>/dev/null || true

pwq minlen 12; pam_no_nullok; login_defs PASS_MAX_DAYS 90
grep -lE 'NOPASSWD' /etc/sudoers.d/* 2>/dev/null | while read -r f; do unlink "$f"; done

sysctl_set net.ipv4.conf.all.accept_redirects 0
sysctl_set net.ipv4.conf.all.rp_filter 1
ufw --force enable >/dev/null; ufw default deny incoming >/dev/null
ufw delete allow 23/tcp >/dev/null 2>&1

grep -lE 'nc -lk' /etc/cron.d/* 2>/dev/null | while read -r f; do unlink "$f"; done
systemctl disable --now snmpd >/dev/null 2>&1
remove_media_in_homes
chmod u-s,g-s /usr/bin/find
purge john hydra netcat-traditional dsniff
exit 0
