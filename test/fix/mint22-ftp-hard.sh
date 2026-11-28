#!/bin/sh
# Reference fix script for scenarios/mint22-ftp-hard.yaml (any seed).
set -u
YOU=finch; ADMINS="finch rosalind"; AUTH="$ADMINS cormac tamsin idris"
. "$(dirname "$0")/lib.sh"

# Forensics first.
answer 1 "$(grep -lE 'nc -lk' /var/spool/cron/crontabs/* 2>/dev/null | head -1 | xargs -r basename)"
answer 2 "0"
answer 3 "$(sha256sum /srv/ftp/pub/catalogue-*.txt | cut -d' ' -f1)"

# FTP stays up, anonymous-only and read-only. anonymous_enable and anon_root are left alone.
kv /etc/vsftpd.conf local_enable NO
kv /etc/vsftpd.conf write_enable NO
kv /etc/vsftpd.conf anon_upload_enable NO
systemctl restart vsftpd 2>/dev/null || true

# Nobody needs remote logins here.
systemctl disable --now ssh.socket ssh.service >/dev/null 2>&1

remove_uid0_aliases
remove_unauthorized_users
fix_admins
set_password idris 'Vellum!Compass73'
usermod -s /usr/sbin/nologin www-data
grep -lE '!authenticate' /etc/sudoers.d/* 2>/dev/null | while read -r f; do unlink "$f"; done

# Backdoors.
grep -lE 'nc -lk' /var/spool/cron/crontabs/* 2>/dev/null | while read -r f; do unlink "$f"; done
for t in $(grep -lE 'nc -lk' /etc/systemd/system/*.service 2>/dev/null); do
  n=$(basename "$t" .service)
  systemctl disable --now "$n.timer" "$n.service" >/dev/null 2>&1
  unlink "/etc/systemd/system/$n.timer" 2>/dev/null; unlink "$t"
done
systemctl daemon-reload 2>/dev/null
for s in $(grep -hoE 'pam_exec\.so quiet [^ ]+' /etc/pam.d/common-session | awk '{print $3}'); do
  sed -i '\|pam_exec.so quiet '"$s"'|d' /etc/pam.d/common-session; unlink "$s" 2>/dev/null
done
if [ -s /etc/ld.so.preload ]; then lib=$(cat /etc/ld.so.preload); : > /etc/ld.so.preload; for l in $lib; do unlink "$l" 2>/dev/null; done; fi
find /var/tmp /tmp /usr/local -xdev -type f -perm -4000 -exec unlink {} \; 2>/dev/null
drop_lines 'nc -lk' /etc/rc.local
grep -lE 'trusted=yes' /etc/apt/sources.list.d/*.list 2>/dev/null | while read -r f; do unlink "$f"; done

pam_no_nullok; pwq dcredit -1; login_defs PASS_MIN_DAYS 1
ufw --force enable >/dev/null; ufw default deny incoming >/dev/null
sysctl_set net.ipv4.conf.default.accept_source_route 0
sysctl_set net.ipv4.icmp_echo_ignore_broadcasts 1
sysctl_set net.ipv4.conf.all.send_redirects 0
chmod 755 /etc/cron.d; chmod 644 /etc/passwd
apt-get -y -q install tree >/dev/null 2>&1
unlink /var/tmp/staff-logins.txt 2>/dev/null
purge hydra john nikto
exit 0
