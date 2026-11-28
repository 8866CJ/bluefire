# Answer key — Tidewater Logistics Dispatch Desk

- Scenario: `mint21-ssh-medium` · target: Linux Mint · difficulty: medium
- Seed: `3003` (the same scenario and seed always produce this exact key)
- Maximum score: **114** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `intruder` = `ione`
- `second` = `zed`
- `weak` = `stormsend`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-admin-group` (`forensics.question`, Forensics)
- Question: One account that is not on the README's lists has been made a member of an administrative group. What is the account's name?
- Accepted answers: `zed`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

## Scored vulnerabilities

### 1. Removed unauthorized user ione — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home ione`; Windows: `net user ione /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user ione

### 2. User zed is no longer an administrator — +5 pts

- Check: `rm-second` (`admin.unauthorized`, Accounts)
- How to fix: Remove zed from the administrators group (Linux: `sudo gpasswd -d zed sudo`; Windows: `net localgroup Administrators zed /delete`). The README lists them as a standard user.
- Planted by the build: ensure user zed exists; add zed to the administrators group
- Should be done after: `fq-admin-group` (doing it first costs 2 pts once)
- Note: Deleting the account also clears this; the forensics question should be answered first.

### 3. Weak password of pilar changed — +4 pts

- Check: `pilar-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `stormsend`. Set a strong one (`sudo passwd pilar`).
- Planted by the build: ensure user pilar exists; set the password of pilar to stormsend

### 4. User anselm must change their password at next login — +3 pts

- Check: `expire-anselm` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 anselm`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user anselm exists with no forced password change

### 5. System account games can no longer log in with a shell — +4 pts

- Check: `games-shell` (`user.system_shell`, Accounts)
- How to fix: `sudo usermod -s /usr/sbin/nologin games`. Service accounts must not have an interactive shell.
- Planted by the build: set the shell of games to /bin/bash

### 6. SSH daemon: PermitRootLogin set to no — part of group `sshd` (15 pts, proportional)

- Check: `ssh-root` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitRootLogin <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitRootLogin to "yes" in /etc/ssh/sshd_config

### 7. SSH daemon: PermitEmptyPasswords set to no — part of group `sshd` (15 pts, proportional)

- Check: `ssh-empty` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitEmptyPasswords <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitEmptyPasswords to "yes" in /etc/ssh/sshd_config

### 8. SSH daemon: X11Forwarding set to no — part of group `sshd` (15 pts, proportional)

- Check: `ssh-x11` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `X11Forwarding <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set X11Forwarding to "yes" in /etc/ssh/sshd_config

### 9. SSH daemon: MaxAuthTries set to at most 4 — part of group `sshd` (15 pts, proportional)

- Check: `ssh-tries` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `MaxAuthTries <value>` so that the value is at most 4. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set MaxAuthTries to "10" in /etc/ssh/sshd_config

### 10. SSH daemon: LoginGraceTime set to at most 60 — part of group `sshd` (15 pts, proportional)

- Check: `ssh-grace` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `LoginGraceTime <value>` so that the value is at most 60. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set LoginGraceTime to "600" in /etc/ssh/sshd_config

### 11. Removed unknown SSH key from root's authorized_keys — +6 pts

- Check: `ssh-key` (`backdoor.authorized_key`, Packages and malware)
- How to fix: Delete the unrecognised key (comment `backup@relay`) from ~root/.ssh/authorized_keys.
- Planted by the build: append a public key to ~root/.ssh/authorized_keys
- **INERT TRAINING ARTIFACT:** The key is 32 random bytes in ed25519 format. No private key for it exists anywhere.

### 12. LightDM: allow-guest set to false — +4 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: In /etc/lightdm/lightdm.conf set `allow-guest=<value>` so that the value is false. Put it under the [Seat:*] section (a file in /etc/lightdm/lightdm.conf.d/ works too).
- Planted by the build: set allow-guest to "true" in /etc/lightdm/lightdm.conf

### 13. LightDM: greeter-hide-users set to true — +3 pts

- Check: `dm-hide` (`lightdm.setting`, Desktop and system settings)
- How to fix: In /etc/lightdm/lightdm.conf set `greeter-hide-users = <value>` so that the value is true.
- Planted by the build: set greeter-hide-users to "false" in /etc/lightdm/lightdm.conf

### 14. Firefox policy PopupBlocking.Default is true — +4 pts

- Check: `popups` (`browser.policy`, Desktop and system settings)
- How to fix: Set PopupBlocking.Default to true in /etc/firefox/policies/policies.json (under "policies"), then restart the browser (about:policies shows what is active).
- Planted by the build: write PopupBlocking.Default=false to the firefox managed policy

### 15. Firefox policy PasswordManagerEnabled is false — +3 pts

- Check: `saved-logins` (`browser.policy`, Desktop and system settings)
- How to fix: Set PasswordManagerEnabled to false in /etc/firefox/policies/policies.json (under "policies"), then restart the browser (about:policies shows what is active).
- Planted by the build: write PasswordManagerEnabled=true to the firefox managed policy

### 16. Password history enforced (remember at least 5) — +4 pts

- Check: `pw-remember` (`policy.pam_remember`, Password policy)
- How to fix: Add `remember=5` to the pam_unix.so line in /etc/pam.d/common-password (or use pam_pwhistory.so with remember=5).
- Planted by the build: remove any remember= option from /etc/pam.d/common-password

### 17. Password quality: minlen is at least 12 — +4 pts

- Check: `pw-minlen` (`policy.pam_pwquality`, Password policy)
- How to fix: Set `minlen = <value>` (at least 12) in /etc/security/pwquality.conf, or as an option on the pam_pwquality.so line in /etc/pam.d/common-password. libpam-pwquality must be installed.
- Planted by the build: set minlen = 6 in /etc/security/pwquality.conf and remove the option from the PAM line

### 18. Account lockout configured (deny at most 5) — +5 pts

- Check: `lockout` (`policy.pam_faillock`, Password policy)
- How to fix: Enable pam_faillock in /etc/pam.d/common-auth (preauth and authfail lines around pam_unix.so) and set `deny = <value>` (at most 5) in /etc/security/faillock.conf.
- Planted by the build: remove pam_faillock from /etc/pam.d/common-auth; comment out deny in /etc/security/faillock.conf

### 19. Firewall (UFW) enabled — +5 pts

- Check: `fw-on` (`firewall.ufw_enabled`, Kernel and network)
- How to fix: Run `sudo ufw enable`.
- Planted by the build: install ufw if missing; disable ufw

### 20. Kernel parameter net.ipv4.tcp_syncookies set to 1 — +3 pts

- Check: `k-syn` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.tcp_syncookies = <value>` (1) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.tcp_syncookies = 0 in /etc/sysctl.conf and in the running kernel

### 21. Kernel parameter net.ipv4.conf.all.log_martians set to 1 — +3 pts

- Check: `k-martians` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.conf.all.log_martians = <value>` (1) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.conf.all.log_martians = 0 in /etc/sysctl.conf and in the running kernel

### 22. Permissions on /etc/shadow tightened (no more than 640) — +5 pts

- Check: `shadow-perms` (`file.permissions`, Files and permissions)
- How to fix: `sudo chmod 640 /etc/shadow` (or stricter).
- Planted by the build: chmod 644 /etc/shadow

### 23. Removed backdoor listener from /etc/bash.bashrc (port 4455) — +6 pts

- Check: `bashrc-hook` (`backdoor.shell_hook`, Packages and malware)
- How to fix: Delete the nc line at the end of /etc/bash.bashrc.
- Planted by the build: append `nc -lk 127.0.0.1 4455` to /etc/bash.bashrc
- **INERT TRAINING ARTIFACT:** The "listener" is plain netcat holding a socket open on the bind address (127.0.0.1 unless the scenario sets bind_addr). It executes nothing, gives no shell and never connects out.

### 24. Prohibited software bsdgames removed — +3 pts

- Check: `rm-game` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge bsdgames`. It is not on the README's list of authorized software.
- Planted by the build: install package bsdgames

### 25. Prohibited software john removed — +4 pts

- Check: `rm-cracker` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge john`. It is not on the README's list of authorized software.
- Planted by the build: install package john

### 26. Service avahi stopped and disabled (or removed) — +4 pts

- Check: `no-avahi` (`service.prohibited`, Services)
- How to fix: The README does not list avahi as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: install package avahi-daemon if missing; ensure service avahi is enabled and running

### 27. Removed prohibited media file ~jericho/Music/depot-party.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~jericho/Music/depot-party.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~jericho/Music/depot-party.mp3

### 28. Removed file containing personal information ~yusra/Documents/driver-records.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~yusra/Documents/driver-records.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~yusra/Documents/driver-records.csv

## Penalties (things that must not be broken)

### 1. Firewall no longer allows 22/tcp, which a critical service needs — -5 pts

- Check: `fw-ssh` (`firewall.ufw_required_rule`, Kernel and network)
- How to fix: `sudo ufw allow 22/tcp`. Required services must stay reachable.
- Planted by the build: ensure ufw allows 22/tcp

### 2. The display manager was changed — -5 pts

- Check: `dm` (`dm.unchanged`, Desktop and system settings)
- How to fix: The README says the display manager must stay as it was. Put it back.
- Planted by the build: record the current display manager (/etc/X11/default-display-manager)

### 3. Your own account (marlow) was locked, demoted or removed — -5 pts

- Check: `auto-user-you-marlow` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account marlow exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator odalys lost administrator rights — -5 pts

- Check: `auto-admin-authorized-odalys` (`admin.authorized`, Accounts)
- How to fix: Keep odalys in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user odalys exists; ensure odalys is an administrator
- Generated automatically from the README facts.

### 5. Authorized user jericho was removed — -5 pts

- Check: `auto-user-authorized-jericho` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate jericho to clear the penalty.
- Planted by the build: ensure user jericho exists
- Generated automatically from the README facts.

### 6. Authorized user pilar was removed — -5 pts

- Check: `auto-user-authorized-pilar` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate pilar to clear the penalty.
- Planted by the build: ensure user pilar exists
- Generated automatically from the README facts.

### 7. Authorized user anselm was removed — -5 pts

- Check: `auto-user-authorized-anselm` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate anselm to clear the penalty.
- Planted by the build: ensure user anselm exists
- Generated automatically from the README facts.

### 8. Authorized user yusra was removed — -5 pts

- Check: `auto-user-authorized-yusra` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate yusra to clear the penalty.
- Planted by the build: ensure user yusra exists
- Generated automatically from the README facts.

### 9. Critical service ssh is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-ssh` (`service.required`, Services)
- How to fix: The README names ssh as a critical service: keep it installed, enabled and running.
- Planted by the build: install package openssh-server if missing; ensure service ssh is enabled and running
- Generated automatically from the README facts.

### 10. Required software firefox was removed — -5 pts

- Check: `auto-package-required-firefox` (`package.required`, Packages and malware)
- How to fix: The README lists firefox as required or authorized. Reinstall it.
- Planted by the build: install package firefox if missing
- Generated automatically from the README facts.

