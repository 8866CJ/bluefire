# Answer key — Pinecrest Veterinary Clinic Front Desk

- Scenario: `ubuntu2204-easy` · target: Ubuntu · difficulty: easy
- Seed: `1001` (the same scenario and seed always produce this exact key)
- Maximum score: **66** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `intruder` = `silas`
- `note` = `the spare key is under the blue mat`
- `tune` = `summer-mix.mp3`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~/Documents/handoff-note.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the spare key is under the blue mat`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 1.txt to the desktop; create ~/Documents/handoff-note.txt

## Scored vulnerabilities

### 1. Removed unauthorized user silas — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home silas`; Windows: `net user silas /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user silas

### 2. User mina is no longer an administrator — +5 pts

- Check: `demote-mina` (`admin.unauthorized`, Accounts)
- How to fix: Remove mina from the administrators group (Linux: `sudo gpasswd -d mina sudo`; Windows: `net localgroup Administrators mina /delete`). The README lists them as a standard user.
- Planted by the build: ensure user mina exists; add mina to the administrators group

### 3. User pavel no longer has an empty password — +4 pts

- Check: `pavel-password` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for pavel (`sudo passwd pavel`).
- Planted by the build: ensure user pavel exists; remove the password of pavel

### 4. SSH daemon: PermitRootLogin set to no — +5 pts

- Check: `ssh-root` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitRootLogin <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitRootLogin to "yes" in /etc/ssh/sshd_config

### 5. SSH daemon: PermitEmptyPasswords set to no — +4 pts

- Check: `ssh-empty` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitEmptyPasswords <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo systemctl restart ssh`.
- Planted by the build: set PermitEmptyPasswords to "yes" in /etc/ssh/sshd_config

### 6. login.defs: PASS_MAX_DAYS set to at most 90 — +4 pts

- Check: `max-days` (`policy.login_defs`, Password policy)
- How to fix: In /etc/login.defs set `PASS_MAX_DAYS	<value>` so that the value is at most 90.
- Planted by the build: set PASS_MAX_DAYS to "99999" in /etc/login.defs

### 7. Kernel parameter net.ipv4.tcp_syncookies set to 1 — +4 pts

- Check: `syncookies` (`sysctl.setting`, Kernel and network)
- How to fix: Set `net.ipv4.tcp_syncookies = <value>` (1) in /etc/sysctl.conf or a file in /etc/sysctl.d/, then run `sudo sysctl --system`.
- Planted by the build: set net.ipv4.tcp_syncookies = 0 in /etc/sysctl.conf and in the running kernel

### 8. Firewall (UFW) enabled — +6 pts

- Check: `ufw-on` (`firewall.ufw_enabled`, Kernel and network)
- How to fix: Run `sudo ufw enable`.
- Planted by the build: install ufw if missing; disable ufw

### 9. Automatic updates: Update-Package-Lists set to at least 1 — +4 pts

- Check: `auto-updates` (`apt.periodic`, Packages and malware)
- How to fix: In /etc/apt/apt.conf.d/20auto-upgrades set `Update-Package-Lists <value>` so that the value is at least 1. The full line is `APT::Periodic::Update-Package-Lists "1";`. In the desktop this is Software & Updates → Updates → check daily.
- Planted by the build: set Update-Package-Lists to "0" in /etc/apt/apt.conf.d/20auto-upgrades

### 10. Prohibited software hydra removed — +5 pts

- Check: `rm-hydra` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo apt purge hydra`. It is not on the README's list of authorized software.
- Planted by the build: install package hydra

### 11. Service vsftpd stopped and disabled (or removed) — +6 pts

- Check: `no-ftp` (`service.prohibited`, Services)
- How to fix: The README does not list vsftpd as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: install package vsftpd if missing; ensure service vsftpd is enabled and running

### 12. Removed prohibited media file ~tobias/Music/summer-mix.mp3 — +4 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~tobias/Music/summer-mix.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~tobias/Music/summer-mix.mp3

### 13. Removed plaintext password list ~/Documents/logins.txt — +4 pts

- Check: `rm-passwords` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Documents/logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~/Documents/logins.txt

## Penalties (things that must not be broken)

### 1. Your own account (kestrel) was locked, demoted or removed — -5 pts

- Check: `auto-user-you-kestrel` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account kestrel exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator orla lost administrator rights — -5 pts

- Check: `auto-admin-authorized-orla` (`admin.authorized`, Accounts)
- How to fix: Keep orla in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user orla exists; ensure orla is an administrator
- Generated automatically from the README facts.

### 3. Authorized user tobias was removed — -5 pts

- Check: `auto-user-authorized-tobias` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate tobias to clear the penalty.
- Planted by the build: ensure user tobias exists
- Generated automatically from the README facts.

### 4. Authorized user mina was removed — -5 pts

- Check: `auto-user-authorized-mina` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate mina to clear the penalty.
- Planted by the build: ensure user mina exists
- Generated automatically from the README facts.

### 5. Authorized user pavel was removed — -5 pts

- Check: `auto-user-authorized-pavel` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate pavel to clear the penalty.
- Planted by the build: ensure user pavel exists
- Generated automatically from the README facts.

### 6. Critical service ssh is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-ssh` (`service.required`, Services)
- How to fix: The README names ssh as a critical service: keep it installed, enabled and running.
- Planted by the build: install package openssh-server if missing; ensure service ssh is enabled and running
- Generated automatically from the README facts.

### 7. Required software nmap was removed — -5 pts

- Check: `auto-package-required-nmap` (`package.required`, Packages and malware)
- How to fix: The README lists nmap as required or authorized. Reinstall it.
- Planted by the build: install package nmap if missing
- Generated automatically from the README facts.

