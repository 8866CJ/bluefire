# Answer key — Larkspur Community Library Web Server

- Scenario: `ubuntu2404-medium` · target: Ubuntu · difficulty: medium
- Seed: `2002` (the same scenario and seed always produce this exact key)
- Maximum score: **126** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `bdport` = `34120`
- `ghost` = `sysbackup`
- `intruder` = `corvin`
- `memo` = `e6d9b3d87cdc`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A scheduled job on this machine keeps a network listener running. Which TCP port does it listen on?
- Accepted answers: `34120`, `34120/tcp`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file /srv/media/board-minutes.txt?
- Accepted answers: `f96bdbafa63562ec8a00264eab44228cc04e4aceddebdb92445171f639ffbf1e`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 2.txt to the desktop; create /srv/media/board-minutes.txt

## Scored vulnerabilities

### 1. Removed unauthorized user corvin — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home corvin`; Windows: `net user corvin /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user corvin

### 2. Removed hidden UID 0 account sysbackup — +6 pts

- Check: `rm-ghost` (`user.hidden_uid0`, Accounts)
- How to fix: `awk -F: '$3==0' /etc/passwd` shows every root-equivalent account. Only root should be listed: delete the sysbackup line from /etc/passwd and /etc/shadow (userdel refuses UID 0 aliases).
- Planted by the build: create account sysbackup with UID 0

### 3. User lowell is no longer an administrator — +4 pts

- Check: `demote-lowell` (`admin.unauthorized`, Accounts)
- How to fix: Remove lowell from the administrators group (Linux: `sudo gpasswd -d lowell sudo`; Windows: `net localgroup Administrators lowell /delete`). The README lists them as a standard user.
- Planted by the build: ensure user lowell exists; add lowell to the administrators group

### 4. Weak password of beatrix changed — +5 pts

- Check: `beatrix-password` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `stormsend`. Set a strong one (`sudo passwd beatrix`).
- Planted by the build: ensure user beatrix exists; set the password of beatrix to stormsend

### 5. Group cataloguers created with the requested members — +4 pts

- Check: `new-group` (`task.group`, Accounts)
- How to fix: Create the group and add dmitri, saoirse (Linux: `sudo groupadd cataloguers`, `sudo gpasswd -a <user> cataloguers`; Windows: `net localgroup cataloguers /add`).
- Planted by the build: none (verifies that group cataloguers does not exist yet)

### 6. Account fenwick created as requested — +4 pts

- Check: `new-hire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account fenwick does not exist yet)

### 7. SSH daemon: PermitRootLogin set to no — part of group `ssh-hardening` (12 pts, proportional)

- Check: `ssh-root` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitRootLogin <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitRootLogin to "yes" in /etc/ssh/sshd_config

### 8. SSH daemon: PermitEmptyPasswords set to no — part of group `ssh-hardening` (12 pts, proportional)

- Check: `ssh-empty` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitEmptyPasswords <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitEmptyPasswords to "yes" in /etc/ssh/sshd_config

### 9. SSH daemon: MaxAuthTries set to at most 4 — part of group `ssh-hardening` (12 pts, proportional)

- Check: `ssh-tries` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `MaxAuthTries <value>` so that the value is at most 4. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set MaxAuthTries to "20" in /etc/ssh/sshd_config

### 10. SSH daemon: X11Forwarding set to no — part of group `ssh-hardening` (12 pts, proportional)

- Check: `ssh-x11` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `X11Forwarding <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set X11Forwarding to "yes" in /etc/ssh/sshd_config

### 11. Apache: ServerTokens set to Prod — +4 pts

- Check: `apache-tokens` (`apache.setting`, Service hardening)
- How to fix: In /etc/apache2/conf-enabled/security.conf set `ServerTokens <value>` so that the value is Prod. Then `sudo systemctl reload apache2`.
- Planted by the build: install package apache2 if missing; set ServerTokens to "Full" in /etc/apache2/conf-enabled/security.conf

### 12. Apache directory listing disabled — +4 pts

- Check: `apache-listing` (`apache.directory_listing`, Service hardening)
- How to fix: Remove `Indexes` from every `Options` line (or use `Options -Indexes`) in /etc/apache2/apache2.conf and the enabled sites, then reload apache2.
- Planted by the build: install package apache2 if missing; ensure `Options Indexes` is set for /var/www/ in /etc/apache2/apache2.conf

### 13. Removed exposed Git repository from the web root — +5 pts

- Check: `web-git` (`web.exposed`, Service hardening)
- How to fix: Delete /var/www/html/.git (or move it out of the web root). Anyone who can reach the site can download it.
- Planted by the build: create /var/www/html/.git

### 14. Password quality: minlen is at least 10 — +4 pts

- Check: `pw-minlen` (`policy.pam_pwquality`, Password policy)
- How to fix: Set `minlen = <value>` (at least 10) in /etc/security/pwquality.conf, or as an option on the pam_pwquality.so line in /etc/pam.d/common-password. libpam-pwquality must be installed.
- Planted by the build: set minlen = 4 in /etc/security/pwquality.conf and remove the option from the PAM line

### 15. Empty passwords are no longer accepted by PAM (nullok removed) — +4 pts

- Check: `pw-nullok` (`policy.pam_nullok`, Password policy)
- How to fix: Delete the `nullok` option from the pam_unix.so line in /etc/pam.d/common-auth.
- Planted by the build: add nullok to the pam_unix.so line in /etc/pam.d/common-auth

### 16. login.defs: PASS_MAX_DAYS set to at most 90 — +3 pts

- Check: `pw-maxdays` (`policy.login_defs`, Password policy)
- How to fix: In /etc/login.defs set `PASS_MAX_DAYS	<value>` so that the value is at most 90.
- Planted by the build: set PASS_MAX_DAYS to "99999" in /etc/login.defs

### 17. Removed password-less sudo rule for lowell — +5 pts

- Check: `sudo-nopasswd` (`sudoers.rule`, Files and permissions)
- How to fix: Remove the `NOPASSWD` rule for lowell from /etc/sudoers.d (use `sudo visudo -f <file>`).
- Planted by the build: create /etc/sudoers.d/90-local-admin containing `lowell ALL=(ALL:ALL) NOPASSWD: ALL`

### 18. Kernel parameter net.ipv4.conf.all.accept_redirects set to 0 — +3 pts

- Check: `k-aslr` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.all.accept_redirects = <value>` (0) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.all.accept_redirects = 1 in /etc/sysctl.conf and in the running kernel

### 19. Kernel parameter net.ipv4.conf.all.rp_filter set to 1 or 2 — +3 pts

- Check: `k-rpfilter` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.all.rp_filter = <value>` (1 or 2) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.all.rp_filter = 0 in /etc/sysctl.conf and in the running kernel

### 20. Firewall (UFW) enabled — +5 pts

- Check: `fw-on` (`firewall.ufw_enabled`, Kernel and network)
- How to fix: Run `sudo ufw enable`.
- Planted by the build: install ufw if missing; disable ufw

### 21. UFW: DEFAULT_INPUT_POLICY set to DROP or REJECT — +4 pts

- Check: `fw-default` (`firewall.ufw_default`, Kernel and network)
- How to fix: In /etc/default/ufw set `DEFAULT_INPUT_POLICY=<value>` so that the value is DROP or REJECT. The supported way is `sudo ufw default deny incoming`.
- Planted by the build: install package ufw if missing; set DEFAULT_INPUT_POLICY to "\"ACCEPT\"" in /etc/default/ufw
- Only scores after: `fw-on`

### 22. Removed unnecessary firewall rule allowing 23/tcp — +3 pts

- Check: `fw-telnet` (`firewall.ufw_extra_rule`, Kernel and network)
- How to fix: `sudo ufw status numbered`, then `sudo ufw delete allow 23/tcp`. Only ports of required services should be open.
- Planted by the build: add ufw rule: allow 23/tcp

### 23. Removed cron job that keeps a backdoor listener running (port 34120) — +7 pts

- Check: `backdoor-cron` (`backdoor.cron`, Packages and malware)
- How to fix: Delete the entry in /etc/cron.d/logrotate-extra (look through /etc/crontab, /etc/cron.d/ and `crontab -l -u <user>` for every user), then kill the running nc process.
- Planted by the build: add a cron entry to /etc/cron.d/logrotate-extra that runs `nc -lk 127.0.0.1 34120`
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 24. Service snmp stopped and disabled (or removed) — +4 pts

- Check: `no-snmp` (`service.prohibited`, Services)
- How to fix: The README does not list snmp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: install package snmpd if missing; ensure service snmp is enabled and running

### 25. Removed prohibited media file ~anneke/Videos/weekend.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~anneke/Videos/weekend.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~anneke/Videos/weekend.mp4

### 26. Removed SUID bit from /usr/bin/find — +5 pts

- Check: `suid-find` (`suid.unauthorized`, Files and permissions)
- How to fix: `sudo chmod u-s,g-s /usr/bin/find`. This program is not meant to run with elevated rights; with the bit set any user can use it to act as root.
- Planted by the build: set the SUID bit on /usr/bin/find

### 27. Prohibited software john removed — +4 pts

- Check: `rm-john` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge john`. It is not on the README's list of authorized software.
- Planted by the build: install package john

### 28. Prohibited software dsniff removed — +4 pts

- Check: `rm-dsniff` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge dsniff`. It is not on the README's list of authorized software.
- Planted by the build: install package dsniff

## Penalties (things that must not be broken)

### 1. Firewall no longer allows 80/tcp, which a critical service needs — -4 pts

- Check: `fw-http` (`firewall.ufw_required_rule`, Kernel and network)
- How to fix: `sudo ufw allow 80/tcp`. Required services must stay reachable.
- Planted by the build: ensure ufw allows 80/tcp

### 2. Business file /srv/media/story-hour-intro.mp3 was deleted — -4 pts

- Check: `keep-media` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore /srv/media/story-hour-intro.mp3.
- Planted by the build: create /srv/media/story-hour-intro.mp3 if it does not exist

### 3. The time zone was changed — -3 pts

- Check: `tz` (`timezone.unchanged`, Desktop and system settings)
- How to fix: The README says the time zone must stay as it was. Put it back.
- Planted by the build: record the current time zone (/etc/timezone)

### 4. Your own account (wren) was locked, demoted or removed — -4 pts

- Check: `auto-user-you-wren` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wren exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 5. Authorized administrator halloran lost administrator rights — -4 pts

- Check: `auto-admin-authorized-halloran` (`admin.authorized`, Accounts)
- How to fix: Keep halloran in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user halloran exists; ensure halloran is an administrator
- Generated automatically from the README facts.

### 6. Authorized administrator beatrix lost administrator rights — -4 pts

- Check: `auto-admin-authorized-beatrix` (`admin.authorized`, Accounts)
- How to fix: Keep beatrix in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user beatrix exists; ensure beatrix is an administrator
- Generated automatically from the README facts.

### 7. Authorized user dmitri was removed — -4 pts

- Check: `auto-user-authorized-dmitri` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dmitri to clear the penalty.
- Planted by the build: ensure user dmitri exists
- Generated automatically from the README facts.

### 8. Authorized user saoirse was removed — -4 pts

- Check: `auto-user-authorized-saoirse` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate saoirse to clear the penalty.
- Planted by the build: ensure user saoirse exists
- Generated automatically from the README facts.

### 9. Authorized user lowell was removed — -4 pts

- Check: `auto-user-authorized-lowell` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate lowell to clear the penalty.
- Planted by the build: ensure user lowell exists
- Generated automatically from the README facts.

### 10. Authorized user anneke was removed — -4 pts

- Check: `auto-user-authorized-anneke` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate anneke to clear the penalty.
- Planted by the build: ensure user anneke exists
- Generated automatically from the README facts.

### 11. Critical service apache2 is stopped, disabled or removed — -4 pts

- Check: `auto-service-required-apache2` (`service.required`, Services)
- How to fix: The README names apache2 as a critical service: keep it installed, enabled and running.
- Planted by the build: install package apache2 if missing; ensure service apache2 is enabled and running
- Generated automatically from the README facts.

### 12. Critical service ssh is stopped, disabled or removed — -4 pts

- Check: `auto-service-required-ssh` (`service.required`, Services)
- How to fix: The README names ssh as a critical service: keep it installed, enabled and running.
- Planted by the build: install package openssh-server if missing; ensure service ssh is enabled and running
- Generated automatically from the README facts.

### 13. Required software curl was removed — -4 pts

- Check: `auto-package-required-curl` (`package.required`, Packages and malware)
- How to fix: The README lists curl as required or authorized. Reinstall it.
- Planted by the build: install package curl if missing
- Generated automatically from the README facts.

### 14. Required software nmap was removed — -4 pts

- Check: `auto-package-required-nmap` (`package.required`, Packages and malware)
- How to fix: The README lists nmap as required or authorized. Reinstall it.
- Planted by the build: install package nmap if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 5 pts each time it is detected.
