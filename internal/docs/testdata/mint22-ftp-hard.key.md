# Answer key — Quillfeather Press Download Server

- Scenario: `mint22-ftp-hard` · target: Linux Mint · difficulty: hard
- Seed: `4004` (the same scenario and seed always produce this exact key)
- Maximum score: **161** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `bdport` = `40785`
- `cronuser` = `cormac`
- `ghost` = `ftpsync`
- `tag` = `f8b3a6943d`
- `tport` = `52200`

## Forensics questions

### 1. Forensics Question 1 correct — +8 pts

- Check: `fq-cronuser` (`forensics.question`, Forensics)
- Question: One user's personal crontab starts a network listener. Which user is it?
- Accepted answers: `cormac`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-uid` (`forensics.question`, Forensics)
- Question: An account named ftpsync exists on this machine. What is its numeric user ID (UID)?
- Accepted answers: `0`, `uid 0`, `uid=0`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file /srv/ftp/pub/catalogue-f8b3a6943d.txt?
- Accepted answers: `cdddc7760b83ad85c9088ec2012863f52ca91714a30f592e0b2f75c10e75f9bf`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 3.txt to the desktop; create /srv/ftp/pub/catalogue-f8b3a6943d.txt

## Scored vulnerabilities

### 1. vsftpd: local_enable set to NO — +5 pts

- Check: `ftp-local` (`vsftpd.setting`, Service hardening)
- How to fix: In /etc/vsftpd.conf set `local_enable=<value>` so that the value is NO. Then `sudo systemctl restart vsftpd`.
- Planted by the build: install package vsftpd if missing; set local_enable to "YES" in /etc/vsftpd.conf

### 2. vsftpd: write_enable set to NO — +5 pts

- Check: `ftp-write` (`vsftpd.setting`, Service hardening)
- How to fix: In /etc/vsftpd.conf set `write_enable=<value>` so that the value is NO. Then `sudo systemctl restart vsftpd`.
- Planted by the build: install package vsftpd if missing; set write_enable to "YES" in /etc/vsftpd.conf

### 3. vsftpd: anon_upload_enable set to NO — +5 pts

- Check: `ftp-upload` (`vsftpd.setting`, Service hardening)
- How to fix: In /etc/vsftpd.conf set `anon_upload_enable=<value>` so that the value is NO. Then `sudo systemctl restart vsftpd`.
- Planted by the build: install package vsftpd if missing; set anon_upload_enable to "YES" in /etc/vsftpd.conf
- Only scores after: `ftp-write`

### 4. Service ssh stopped and disabled (or removed) — +6 pts

- Check: `no-ssh` (`service.prohibited`, Services)
- How to fix: The README does not list ssh as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: install package openssh-server if missing; ensure service ssh is enabled and running

### 5. Removed hidden UID 0 account ftpsync — +7 pts

- Check: `rm-ghost` (`user.hidden_uid0`, Accounts)
- How to fix: `awk -F: '$3==0' /etc/passwd` shows every root-equivalent account. Only root should be listed: delete the ftpsync line from /etc/passwd and /etc/shadow (userdel refuses UID 0 aliases).
- Planted by the build: create account ftpsync with UID 0
- Should be done after: `fq-uid` (doing it first costs 3 pts once)

### 6. User tamsin is no longer an administrator — +4 pts

- Check: `tamsin-admin` (`admin.unauthorized`, Accounts)
- How to fix: Remove tamsin from the administrators group (Linux: `sudo gpasswd -d tamsin sudo`; Windows: `net localgroup Administrators tamsin /delete`). The README lists them as a standard user.
- Planted by the build: ensure user tamsin exists; add tamsin to the administrators group

### 7. User idris no longer has an empty password — +4 pts

- Check: `idris-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for idris (`sudo passwd idris`).
- Planted by the build: ensure user idris exists; remove the password of idris

### 8. System account www-data can no longer log in with a shell — +4 pts

- Check: `www-shell` (`user.system_shell`, Accounts)
- How to fix: `sudo usermod -s /usr/sbin/nologin www-data`. Service accounts must not have an interactive shell.
- Planted by the build: set the shell of www-data to /bin/bash

### 9. sudo requires a password again (!authenticate removed) — +6 pts

- Check: `sudo-noauth` (`sudoers.rule`, Files and permissions)
- How to fix: Remove `Defaults !authenticate` from /etc/sudoers and every file in /etc/sudoers.d (use `sudo visudo -f <file>`).
- Planted by the build: create /etc/sudoers.d/10-installer containing `Defaults !authenticate`

### 10. Removed cron job that keeps a backdoor listener running (port 40785) — +6 pts

- Check: `bd-cron` (`backdoor.cron`, Packages and malware)
- How to fix: Delete the entry in /var/spool/cron/crontabs/cormac (look through /etc/crontab, /etc/cron.d/ and `crontab -l -u <user>` for every user), then kill the running nc process.
- Planted by the build: add a cron entry to /var/spool/cron/crontabs/cormac that runs `nc -lk 127.0.0.1 40785`
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.
- Should be done after: `fq-cronuser` (doing it first costs 4 pts once)

### 11. Disabled systemd timer that keeps a backdoor listener running (port 52200) — +7 pts

- Check: `bd-timer` (`backdoor.systemd`, Packages and malware)
- How to fix: `sudo systemctl disable --now fwupd-sync.timer fwupd-sync.service`, then delete both unit files from /etc/systemd/system and run `systemctl daemon-reload`.
- Planted by the build: create /etc/systemd/system/fwupd-sync.service running `nc -lk 127.0.0.1 52200`; create and enable /etc/systemd/system/fwupd-sync.timer
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.

### 12. Removed malicious PAM hook (/usr/local/sbin/pam-session-audit) — +7 pts

- Check: `bd-pam` (`backdoor.pam_hook`, Packages and malware)
- How to fix: Delete the pam_exec.so line that runs /usr/local/sbin/pam-session-audit from /etc/pam.d/common-session (check every file in /etc/pam.d), then delete the script.
- Planted by the build: create /usr/local/sbin/pam-session-audit; add a pam_exec.so line to /etc/pam.d/common-session that runs it
- **INERT TRAINING ARTIFACT:** The script contains only `exit 0`, and the PAM line is `optional`, so logins are unaffected.

### 13. Removed forced library from /etc/ld.so.preload (/usr/local/lib/libsysaudit.so) — +7 pts

- Check: `bd-preload` (`backdoor.ld_preload`, Packages and malware)
- How to fix: Remove the line from /etc/ld.so.preload (the file is normally empty or absent), then delete /usr/local/lib/libsysaudit.so.
- Planted by the build: write an empty shared library to /usr/local/lib/libsysaudit.so; list it in /etc/ld.so.preload
- **INERT TRAINING ARTIFACT:** The library is a valid ELF shared object with no functions and no constructors (source: internal/checks/assets/noop.c). x86-64 only.

### 14. Removed hidden SUID root binary /var/tmp/.fontcache — +6 pts

- Check: `bd-suid` (`backdoor.suid_shell`, Packages and malware)
- How to fix: `sudo find / -xdev -perm -4000 -type f` lists SUID files; /var/tmp/.fontcache does not belong to any package. Delete it.
- Planted by the build: copy /bin/true to /var/tmp/.fontcache and make it SUID root
- **INERT TRAINING ARTIFACT:** The binary is a copy of /bin/true: it exits immediately and cannot give anyone a shell.

### 15. Removed backdoor listener from /etc/rc.local (port 6667) — +5 pts

- Check: `bd-rclocal` (`backdoor.rc_local`, Packages and malware)
- How to fix: Delete the nc line from /etc/rc.local.
- Planted by the build: add `nc -lk 127.0.0.1 6667` to /etc/rc.local
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.

### 16. Removed untrusted APT repository http://mirror.example.invalid/pkgs — +5 pts

- Check: `rogue-repo` (`apt.rogue_source`, Packages and malware)
- How to fix: Delete /etc/apt/sources.list.d/partner-updates.list (or the line). Packages should only come from the distribution's own repositories unless the README says otherwise.
- Planted by the build: create /etc/apt/sources.list.d/partner-updates.list
- **INERT TRAINING ARTIFACT:** The repository URL uses the reserved .invalid domain, which never resolves, so nothing can be downloaded from it.

### 17. Empty passwords are no longer accepted by PAM (nullok removed) — +4 pts

- Check: `pw-nullok` (`policy.pam_nullok`, Password policy)
- How to fix: Delete the `nullok` option from the pam_unix.so line in /etc/pam.d/common-auth.
- Planted by the build: add nullok to the pam_unix.so line in /etc/pam.d/common-auth

### 18. Password quality: dcredit is at most -1 — +3 pts

- Check: `pw-dcredit` (`policy.pam_pwquality`, Password policy)
- How to fix: Set `dcredit = <value>` (at most -1) in /etc/security/pwquality.conf, or as an option on the pam_pwquality.so line in /etc/pam.d/common-password. libpam-pwquality must be installed.
- Planted by the build: set dcredit = 0 in /etc/security/pwquality.conf and remove the option from the PAM line

### 19. login.defs: PASS_MIN_DAYS set to at least 1 — +3 pts

- Check: `pw-mindays` (`policy.login_defs`, Password policy)
- How to fix: In /etc/login.defs set `PASS_MIN_DAYS	<value>` so that the value is at least 1.
- Planted by the build: set PASS_MIN_DAYS to "0" in /etc/login.defs

### 20. Firewall (UFW) enabled — +5 pts

- Check: `fw-on` (`firewall.ufw_enabled`, Kernel and network)
- How to fix: Run `sudo ufw enable`.
- Planted by the build: install ufw if missing; disable ufw

### 21. UFW: DEFAULT_INPUT_POLICY set to DROP or REJECT — +4 pts

- Check: `fw-default` (`firewall.ufw_default`, Kernel and network)
- How to fix: In /etc/default/ufw set `DEFAULT_INPUT_POLICY=<value>` so that the value is DROP or REJECT. The supported way is `sudo ufw default deny incoming`.
- Planted by the build: install package ufw if missing; set DEFAULT_INPUT_POLICY to "\"ACCEPT\"" in /etc/default/ufw
- Only scores after: `fw-on`

### 22. Kernel parameter net.ipv4.conf.default.accept_source_route set to 0 — +3 pts

- Check: `k-ptrace` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.default.accept_source_route = <value>` (0) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.default.accept_source_route = 1 in /etc/sysctl.conf and in the running kernel

### 23. Kernel parameter net.ipv4.icmp_echo_ignore_broadcasts set to 1 — +3 pts

- Check: `k-icmp` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.icmp_echo_ignore_broadcasts = <value>` (1) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.icmp_echo_ignore_broadcasts = 0 in /etc/sysctl.conf and in the running kernel

### 24. Kernel parameter net.ipv4.conf.all.send_redirects set to 0 — +3 pts

- Check: `k-redirects` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.all.send_redirects = <value>` (0) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.all.send_redirects = 1 in /etc/sysctl.conf and in the running kernel

### 25. Permissions on /etc/cron.d tightened (no more than 755) — +4 pts

- Check: `cron-perms` (`file.permissions`, Files and permissions)
- How to fix: `sudo chmod 755 /etc/cron.d` (or stricter).
- Planted by the build: chmod 777 /etc/cron.d

### 26. Permissions on /etc/passwd tightened (no more than 644) — +5 pts

- Check: `passwd-perms` (`file.permissions`, Files and permissions)
- How to fix: `sudo chmod 644 /etc/passwd` (or stricter).
- Planted by the build: chmod 666 /etc/passwd

### 27. Installed required package tree — +3 pts

- Check: `need-tree` (`package.must_install`, Packages and malware)
- How to fix: `sudo apt install tree`.
- Planted by the build: remove package tree if it is installed

### 28. Removed plaintext password list /var/tmp/staff-logins.txt — +4 pts

- Check: `rm-upload` (`file.prohibited`, Files and permissions)
- How to fix: Delete /var/tmp/staff-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at /var/tmp/staff-logins.txt

### 29. Prohibited software hydra removed — +4 pts

- Check: `rm-hydra` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge hydra`. It is not on the README's list of authorized software.
- Planted by the build: install package hydra

### 30. Prohibited software nikto removed — +4 pts

- Check: `rm-nikto` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge nikto`. It is not on the README's list of authorized software.
- Planted by the build: install package nikto

## Penalties (things that must not be broken)

### 1. vsftpd: anonymous_enable no longer YES — -6 pts

- Check: `ftp-anon` (`vsftpd.keep`, Service hardening)
- How to fix: The README requires anonymous_enable to stay YES in /etc/vsftpd.conf. Put it back.
- Planted by the build: install package vsftpd if missing; ensure anonymous_enable is "YES" in /etc/vsftpd.conf

### 2. vsftpd: anon_root no longer /srv/ftp — -4 pts

- Check: `ftp-root` (`vsftpd.keep`, Service hardening)
- How to fix: The README requires anon_root to stay /srv/ftp in /etc/vsftpd.conf. Put it back.
- Planted by the build: install package vsftpd if missing; ensure anon_root is "/srv/ftp" in /etc/vsftpd.conf

### 3. Business file /srv/ftp/pub/cover-reel.mp4 was deleted — -6 pts

- Check: `ftp-file` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore /srv/ftp/pub/cover-reel.mp4.
- Planted by the build: create /srv/ftp/pub/cover-reel.mp4 if it does not exist

### 4. Firewall no longer allows 21/tcp, which a critical service needs — -5 pts

- Check: `fw-ftp` (`firewall.ufw_required_rule`, Kernel and network)
- How to fix: `sudo ufw allow 21/tcp`. Required services must stay reachable.
- Planted by the build: ensure ufw allows 21/tcp

### 5. Your own account (finch) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-finch` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account finch exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 6. Authorized administrator rosalind lost administrator rights — -6 pts

- Check: `auto-admin-authorized-rosalind` (`admin.authorized`, Accounts)
- How to fix: Keep rosalind in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user rosalind exists; ensure rosalind is an administrator
- Generated automatically from the README facts.

### 7. Authorized user cormac was removed — -6 pts

- Check: `auto-user-authorized-cormac` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cormac to clear the penalty.
- Planted by the build: ensure user cormac exists
- Generated automatically from the README facts.

### 8. Authorized user tamsin was removed — -6 pts

- Check: `auto-user-authorized-tamsin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate tamsin to clear the penalty.
- Planted by the build: ensure user tamsin exists
- Generated automatically from the README facts.

### 9. Authorized user idris was removed — -6 pts

- Check: `auto-user-authorized-idris` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate idris to clear the penalty.
- Planted by the build: ensure user idris exists
- Generated automatically from the README facts.

### 10. Critical service vsftpd is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-vsftpd` (`service.required`, Services)
- How to fix: The README names vsftpd as a critical service: keep it installed, enabled and running.
- Planted by the build: install package vsftpd if missing; ensure service vsftpd is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
