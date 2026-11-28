# Answer key — Northgate Mutual Branch Server

- Scenario: `debian12-hard` · target: Debian · difficulty: hard
- Seed: `5005` (the same scenario and seed always produce this exact key)
- Maximum score: **144** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `hookport` = `45687`
- `intruder` = `flint`
- `msg` = `wire cutoff is three pm`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~maeve/Documents/reminder.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `wire cutoff is three pm`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 1.txt to the desktop; create ~maeve/Documents/reminder.txt

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-hook` (`forensics.question`, Forensics)
- Question: A line added to a system-wide shell start-up file opens a network listener at every login. Which TCP port does it use?
- Accepted answers: `45687`, `45687/tcp`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

## Scored vulnerabilities

### 1. Samba [teller-scans]: guest ok set to no — +6 pts

- Check: `smb-guest` (`samba.setting`, Service hardening)
- How to fix: In /etc/samba/smb.conf set `guest ok = <value>` so that the value is no. Then `sudo systemctl restart smbd`.
- Planted by the build: install package samba if missing; set guest ok to "yes" in /etc/samba/smb.conf

### 2. Samba [global]: server min protocol set to a value matching ^SMB[23] — +5 pts

- Check: `smb-v1` (`samba.setting`, Service hardening)
- How to fix: In /etc/samba/smb.conf set `server min protocol = <value>` so that the value is a value matching ^SMB[23]. Then `sudo systemctl restart smbd`.
- Planted by the build: install package samba if missing; set server min protocol to "NT1" in /etc/samba/smb.conf

### 3. Samba [global]: map to guest set to never — +4 pts

- Check: `smb-map` (`samba.setting`, Service hardening)
- How to fix: In /etc/samba/smb.conf set `map to guest = <value>` so that the value is never. Then `sudo systemctl restart smbd`.
- Planted by the build: install package samba if missing; set map to guest to "bad user" in /etc/samba/smb.conf

### 4. MySQL/MariaDB: bind-address set to 127.0.0.1 or localhost or ::1 — part of group `db` (14 pts, all_or_nothing)

- Check: `db-bind` (`mysql.setting`, Service hardening)
- How to fix: In the [mysqld] section of the server config set `bind-address = <value>` so that the value is 127.0.0.1 or localhost or ::1. Then restart the database service.
- Planted by the build: install package default-mysql-server if missing; set bind-address to "0.0.0.0" in the [mysqld] section of the server config

### 5. Database root can no longer log in from any host — part of group `db` (14 pts, all_or_nothing)

- Check: `db-remote-root` (`mysql.account`, Service hardening)
- How to fix: `DROP USER 'root'@'%';` (root should only exist for localhost).
- Planted by the build: install the database server if missing; run: CREATE USER 'root'@'%' IDENTIFIED BY '<random>'

### 6. Anonymous database user removed — part of group `db` (14 pts, all_or_nothing)

- Check: `db-anon` (`mysql.account`, Service hardening)
- How to fix: `DROP USER ''@'localhost';`
- Planted by the build: install the database server if missing; run: CREATE USER ''@'localhost'

### 7. Removed unauthorized user flint — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home flint`; Windows: `net user flint /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user flint

### 8. User bram is no longer an administrator — +4 pts

- Check: `bram-admin` (`admin.unauthorized`, Accounts)
- How to fix: Remove bram from the administrators group (Linux: `sudo gpasswd -d bram sudo`; Windows: `net localgroup Administrators bram /delete`). The README lists them as a standard user.
- Planted by the build: ensure user bram exists; add bram to the administrators group

### 9. Weak password of casimir changed — +4 pts

- Check: `casimir-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `sunshine`. Set a strong one (`sudo passwd casimir`).
- Planted by the build: ensure user casimir exists; set the password of casimir to sunshine

### 10. System account games can no longer log in with a shell — +4 pts

- Check: `games-shell` (`user.system_shell`, Accounts)
- How to fix: `sudo usermod -s /usr/sbin/nologin games`. Service accounts must not have an interactive shell.
- Planted by the build: set the shell of games to /bin/bash

### 11. Group auditors created with the requested members — +4 pts

- Check: `task-auditors` (`task.group`, Accounts)
- How to fix: Create the group and add maeve, ottoline (Linux: `sudo groupadd auditors`, `sudo gpasswd -a <user> auditors`; Windows: `net localgroup auditors /add`).
- Planted by the build: none (verifies that group auditors does not exist yet)

### 12. Account thaddeus created as requested — +5 pts

- Check: `new-admin` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it administrator.
- Planted by the build: none (verifies that account thaddeus does not exist yet)

### 13. Account lockout configured (deny at most 5) — +5 pts

- Check: `lockout` (`policy.pam_faillock`, Password policy)
- How to fix: Enable pam_faillock in /etc/pam.d/common-auth (preauth and authfail lines around pam_unix.so) and set `deny = <value>` (at most 5) in /etc/security/faillock.conf.
- Planted by the build: remove pam_faillock from /etc/pam.d/common-auth; comment out deny in /etc/security/faillock.conf

### 14. Password history enforced (remember at least 5) — +4 pts

- Check: `pw-remember` (`policy.pam_remember`, Password policy)
- How to fix: Add `remember=5` to the pam_unix.so line in /etc/pam.d/common-password (or use pam_pwhistory.so with remember=5).
- Planted by the build: remove any remember= option from /etc/pam.d/common-password

### 15. login.defs: PASS_MAX_DAYS set to at most 90 — +3 pts

- Check: `pw-maxdays` (`policy.login_defs`, Password policy)
- How to fix: In /etc/login.defs set `PASS_MAX_DAYS	<value>` so that the value is at most 90.
- Planted by the build: set PASS_MAX_DAYS to "99999" in /etc/login.defs

### 16. Removed password-less sudo rule for %sudo — +5 pts

- Check: `sudo-nopasswd` (`sudoers.rule`, Files and permissions)
- How to fix: Remove the `NOPASSWD` rule for %sudo from /etc/sudoers.d (use `sudo visudo -f <file>`).
- Planted by the build: create /etc/sudoers.d/99-branch containing `%sudo ALL=(ALL:ALL) NOPASSWD: ALL`

### 17. Permissions on /etc/shadow tightened (no more than 640) — +5 pts

- Check: `shadow-perms` (`file.permissions`, Files and permissions)
- How to fix: `sudo chmod 640 /etc/shadow` (or stricter).
- Planted by the build: chmod 666 /etc/shadow

### 18. Permissions on ~ottoline tightened (no more than 750) — +3 pts

- Check: `home-perms` (`file.permissions`, Files and permissions)
- How to fix: `sudo chmod 750 ~ottoline` (or stricter).
- Planted by the build: chmod 777 ~ottoline

### 19. Removed backdoor listener from /etc/profile (port 45687) — +6 pts

- Check: `bd-hook` (`backdoor.shell_hook`, Packages and malware)
- How to fix: Delete the nc line at the end of /etc/profile.
- Planted by the build: append `nc -lk 127.0.0.1 45687` to /etc/profile
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.
- Should be done after: `fq-hook` (doing it first costs 3 pts once)

### 20. Removed unknown SSH key from gideon's authorized_keys — +6 pts

- Check: `bd-key` (`backdoor.authorized_key`, Packages and malware)
- How to fix: Delete the unrecognised key (comment `backup@relay`) from ~gideon/.ssh/authorized_keys.
- Planted by the build: append a public key to ~gideon/.ssh/authorized_keys
- **INERT TRAINING ARTIFACT:** The key is 32 random bytes in ed25519 format. No private key for it exists anywhere.

### 21. Removed cron job that keeps a backdoor listener running (port 2323) — +6 pts

- Check: `bd-cron` (`backdoor.cron`, Packages and malware)
- How to fix: Delete the entry in /etc/crontab (look through /etc/crontab, /etc/cron.d/ and `crontab -l -u <user>` for every user), then kill the running nc process.
- Planted by the build: add a cron entry to /etc/crontab that runs `nc -lk 127.0.0.1 2323`
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.

### 22. Removed SUID bit from /usr/bin/find — +5 pts

- Check: `suid-find` (`suid.unauthorized`, Files and permissions)
- How to fix: `sudo chmod u-s,g-s /usr/bin/find`. This program is not meant to run with elevated rights; with the bit set any user can use it to act as root.
- Planted by the build: set the SUID bit on /usr/bin/find

### 23. Security updates repository enabled — +5 pts

- Check: `no-security-repo` (`apt.security_repo`, Packages and malware)
- How to fix: Re-enable the `-security` entries in /etc/apt/sources.list (remove the `#`) or set `Enabled: yes` on the security stanza in /etc/apt/sources.list.d/*.sources, then `sudo apt update`.
- Planted by the build: comment out / disable every APT source that provides security updates

### 24. Firewall (UFW) enabled — +5 pts

- Check: `fw-on` (`firewall.ufw_enabled`, Kernel and network)
- How to fix: Run `sudo ufw enable`.
- Planted by the build: install ufw if missing; disable ufw

### 25. Kernel parameter net.ipv4.tcp_syncookies set to 1 — +3 pts

- Check: `k-syn` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.tcp_syncookies = <value>` (1) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.tcp_syncookies = 0 in /etc/sysctl.conf and in the running kernel

### 26. Kernel parameter net.ipv4.conf.all.accept_redirects set to 0 — +3 pts

- Check: `k-redirects` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.all.accept_redirects = <value>` (0) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.all.accept_redirects = 1 in /etc/sysctl.conf and in the running kernel

### 27. Service telnet stopped and disabled (or removed) — +5 pts

- Check: `no-telnet` (`service.prohibited`, Services)
- How to fix: The README does not list telnet as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: install package telnetd openbsd-inetd if missing; ensure service telnet is enabled and running

### 28. Prohibited software hydra removed — +4 pts

- Check: `rm-crack` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge hydra`. It is not on the README's list of authorized software.
- Planted by the build: install package hydra

### 29. Removed file containing personal information ~bram/Downloads/members-export.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~bram/Downloads/members-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~bram/Downloads/members-export.csv

## Penalties (things that must not be broken)

### 1. Firewall no longer allows 445/tcp, which a critical service needs — -6 pts

- Check: `fw-smb` (`firewall.ufw_required_rule`, Kernel and network)
- How to fix: `sudo ufw allow 445/tcp`. Required services must stay reachable.
- Planted by the build: ensure ufw allows 445/tcp

### 2. The time zone was changed — -4 pts

- Check: `tz` (`timezone.unchanged`, Desktop and system settings)
- How to fix: The README says the time zone must stay as it was. Put it back.
- Planted by the build: record the current time zone (/etc/timezone)

### 3. Your own account (sorrel) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-sorrel` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account sorrel exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator gideon lost administrator rights — -6 pts

- Check: `auto-admin-authorized-gideon` (`admin.authorized`, Accounts)
- How to fix: Keep gideon in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user gideon exists; ensure gideon is an administrator
- Generated automatically from the README facts.

### 5. Authorized user maeve was removed — -6 pts

- Check: `auto-user-authorized-maeve` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate maeve to clear the penalty.
- Planted by the build: ensure user maeve exists
- Generated automatically from the README facts.

### 6. Authorized user ottoline was removed — -6 pts

- Check: `auto-user-authorized-ottoline` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ottoline to clear the penalty.
- Planted by the build: ensure user ottoline exists
- Generated automatically from the README facts.

### 7. Authorized user casimir was removed — -6 pts

- Check: `auto-user-authorized-casimir` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate casimir to clear the penalty.
- Planted by the build: ensure user casimir exists
- Generated automatically from the README facts.

### 8. Authorized user bram was removed — -6 pts

- Check: `auto-user-authorized-bram` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bram to clear the penalty.
- Planted by the build: ensure user bram exists
- Generated automatically from the README facts.

### 9. Critical service samba is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-samba` (`service.required`, Services)
- How to fix: The README names samba as a critical service: keep it installed, enabled and running.
- Planted by the build: install package samba if missing; ensure service samba is enabled and running
- Generated automatically from the README facts.

### 10. Critical service mariadb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-mariadb` (`service.required`, Services)
- How to fix: The README names mariadb as a critical service: keep it installed, enabled and running.
- Planted by the build: install package mariadb-server if missing; ensure service mariadb is enabled and running
- Generated automatically from the README facts.

### 11. Required software rsync was removed — -6 pts

- Check: `auto-package-required-rsync` (`package.required`, Packages and malware)
- How to fix: The README lists rsync as required or authorized. Reinstall it.
- Planted by the build: install package rsync if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
