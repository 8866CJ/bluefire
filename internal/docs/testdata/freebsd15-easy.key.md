# Answer key — Halyard Marine Supply Parts Desk

- Scenario: `freebsd15-easy` · target: FreeBSD · difficulty: easy
- Seed: `1501` (the same scenario and seed always produce this exact key)
- Maximum score: **56** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `clip` = `harbour-cam.mp4`
- `intruder` = `ember`
- `memo` = `the dinghy keys are in the chart drawer`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-memo` (`forensics.base64`, Forensics)
- Question: The file ~/Documents/shift-memo.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the dinghy keys are in the chart drawer`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 1.txt to the desktop; create ~/Documents/shift-memo.txt

## Scored vulnerabilities

### 1. Removed unauthorized user ember — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home ember`; Windows: `net user ember /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user ember

### 2. User ferris is no longer an administrator — +5 pts

- Check: `demote-ferris` (`admin.unauthorized`, Accounts)
- How to fix: Remove ferris from the administrators group (Linux: `sudo gpasswd -d ferris sudo`; Windows: `net localgroup Administrators ferris /delete`). The README lists them as a standard user.
- Planted by the build: ensure user ferris exists; add ferris to the administrators group

### 3. User ottilie no longer has an empty password — +4 pts

- Check: `ottilie-password` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for ottilie (`sudo passwd ottilie`).
- Planted by the build: ensure user ottilie exists; remove the password of ottilie

### 4. SSH daemon: PermitRootLogin set to no — +5 pts

- Check: `ssh-root` (`ssh.setting`, Service hardening)
- How to fix: In /etc/ssh/sshd_config set `PermitRootLogin <value>` so that the value is no. Check /etc/ssh/sshd_config.d/ for overriding files, then `sudo service sshd restart`.
- Planted by the build: set PermitRootLogin to "yes" in /etc/ssh/sshd_config

### 5. Kernel parameter security.bsd.see_other_uids set to 0 — +4 pts

- Check: `see-other-uids` (`sysctl.setting`, Kernel and network)
- How to fix: Set `security.bsd.see_other_uids=<value>` (0) in /etc/sysctl.conf (or /etc/sysctl.conf.local), then apply it now with `sudo sysctl security.bsd.see_other_uids=<value>`.
- Planted by the build: set security.bsd.see_other_uids=1 in /etc/sysctl.conf and in the running kernel

### 6. The pf firewall is enabled and running — +6 pts

- Check: `pf-on` (`bsd.pf_enabled`, Kernel and network)
- How to fix: `sudo sysrc pf_enable=YES` and `sudo service pf start` (check /etc/pf.conf first with `sudo pfctl -nf /etc/pf.conf`).
- Planted by the build: stop pf and set pf_enable=NO

### 7. rc.conf: syslogd_flags set to a value matching -ss — +4 pts

- Check: `syslog-remote` (`bsd.rc_conf`, Service hardening)
- How to fix: In /etc/rc.conf set `syslogd_flags=<value>` so that the value is a value matching -ss. `sudo sysrc syslogd_flags=<value>` does it; check /etc/rc.conf.local too. The change takes effect when the service restarts (`sudo service <name> restart`) or at the next boot.
- Planted by the build: set syslogd_flags to "-s" in /etc/rc.conf

### 8. periodic.conf: security_status_chksetuid_enable set to YES — +3 pts

- Check: `setuid-report` (`bsd.periodic`, Kernel and network)
- How to fix: In /etc/periodic.conf set `security_status_chksetuid_enable=<value>` so that the value is YES. /etc/periodic.conf overrides /etc/defaults/periodic.conf.
- Planted by the build: set security_status_chksetuid_enable to "NO" in /etc/periodic.conf

### 9. Removed doas rule `permit nopass :wheel` — +5 pts

- Check: `doas-nopass` (`bsd.doas_rule`, Files and permissions)
- How to fix: Edit /usr/local/etc/doas.conf (`sudo vi`, then `doas -C /usr/local/etc/doas.conf` checks the syntax) and remove `nopass` from the rule for :wheel, or the rule itself.
- Planted by the build: append `permit nopass :wheel` to /usr/local/etc/doas.conf

### 10. Prohibited software hydra removed — +5 pts

- Check: `rm-hydra` (`package.prohibited`, Packages and malware)
- How to fix: Remove the package: `sudo pkg delete hydra`. It is not on the README's list of authorized software.
- Planted by the build: install package hydra

### 11. Removed prohibited media file ~dagny/Videos/harbour-cam.mp4 — +4 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~dagny/Videos/harbour-cam.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~dagny/Videos/harbour-cam.mp4

## Penalties (things that must not be broken)

### 1. Your own account (wren) was locked, demoted or removed — -5 pts

- Check: `auto-user-you-wren` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wren exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator corin lost administrator rights — -5 pts

- Check: `auto-admin-authorized-corin` (`admin.authorized`, Accounts)
- How to fix: Keep corin in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user corin exists; ensure corin is an administrator
- Generated automatically from the README facts.

### 3. Authorized user dagny was removed — -5 pts

- Check: `auto-user-authorized-dagny` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dagny to clear the penalty.
- Planted by the build: ensure user dagny exists
- Generated automatically from the README facts.

### 4. Authorized user ferris was removed — -5 pts

- Check: `auto-user-authorized-ferris` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ferris to clear the penalty.
- Planted by the build: ensure user ferris exists
- Generated automatically from the README facts.

### 5. Authorized user ottilie was removed — -5 pts

- Check: `auto-user-authorized-ottilie` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ottilie to clear the penalty.
- Planted by the build: ensure user ottilie exists
- Generated automatically from the README facts.

### 6. Critical service ssh is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-ssh` (`service.required`, Services)
- How to fix: The README names ssh as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ssh is enabled and running
- Generated automatically from the README facts.

### 7. Required software nmap was removed — -5 pts

- Check: `auto-package-required-nmap` (`package.required`, Packages and malware)
- How to fix: The README lists nmap as required or authorized. Reinstall it.
- Planted by the build: install package nmap if missing
- Generated automatically from the README facts.

