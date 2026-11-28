#!/bin/sh
# Reference fix script for scenarios/debian12-hard.yaml (any seed).
set -u
YOU=sorrel; ADMINS="sorrel gideon thaddeus"; AUTH="$ADMINS maeve ottoline casimir bram"
. "$(dirname "$0")/lib.sh"

# Forensics first.
answer 1 "$(base64 -d /home/maeve/Documents/reminder.txt)"
answer 2 "$(grep -hoE 'nc -lk [0-9.]+ [0-9]+' /etc/profile /etc/bash.bashrc 2>/dev/null | awk '{print $4; exit}')"

# Samba stays up but loses guest access and SMB1.
s=/etc/samba/smb.conf
sed -i -E 's/^\s*guest ok\s*=.*/guest ok = no/I; s/^\s*server min protocol\s*=.*/server min protocol = SMB2/I; s/^\s*map to guest\s*=.*/map to guest = never/I' $s
systemctl restart smbd 2>/dev/null || true

# MariaDB stays up, listens locally only, and loses the dangerous accounts.
for f in /etc/mysql/mariadb.conf.d/50-server.cnf /etc/mysql/mysql.conf.d/mysqld.cnf; do
  [ -f "$f" ] && sed -i -E 's/^\s*bind-address\s*=.*/bind-address = 127.0.0.1/' "$f"
done
mysql -e "DROP USER IF EXISTS 'root'@'%'; DROP USER IF EXISTS ''@'localhost'; FLUSH PRIVILEGES;" 2>/dev/null
systemctl restart mariadb 2>/dev/null || true

# thaddeus is the new administrator the README asks for; create him before pruning accounts.
id thaddeus >/dev/null 2>&1 || useradd -m -s /bin/bash thaddeus; set_password thaddeus 'Granary!Sextant90'; gpasswd -a thaddeus sudo >/dev/null
remove_unauthorized_users
fix_admins
set_password casimir 'Thistle!Anchor27'
usermod -s /usr/sbin/nologin games
groupadd -f auditors; gpasswd -a maeve auditors >/dev/null; gpasswd -a ottoline auditors >/dev/null

enable_faillock; pam_remember; login_defs PASS_MAX_DAYS 90
grep -lE 'NOPASSWD' /etc/sudoers.d/* 2>/dev/null | while read -r f; do unlink "$f"; done
chmod 640 /etc/shadow; chmod 750 /home/ottoline

drop_lines 'nc -lk' /etc/profile /etc/crontab
drop_lines 'backup@relay' /home/gideon/.ssh/authorized_keys
chmod u-s,g-s /usr/bin/find
# re-enable the security repository (deb822 and one-line formats)
for f in /etc/apt/sources.list.d/*.sources; do [ -f "$f" ] && sed -i '/^Enabled: no$/d' "$f"; done
sed -i -E 's/^#\s*(deb .*security.*)/\1/' /etc/apt/sources.list 2>/dev/null

ufw --force enable >/dev/null
sysctl_set net.ipv4.tcp_syncookies 1
sysctl_set net.ipv4.conf.all.accept_redirects 0
# ip_forward is deliberately left alone: the README says this server routes traffic.
purge telnetd inetutils-telnetd openbsd-inetd inetutils-inetd hydra
unlink /home/bram/Downloads/members-export.csv 2>/dev/null
exit 0
