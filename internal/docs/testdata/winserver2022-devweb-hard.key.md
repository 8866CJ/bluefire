# Answer key — Quillfeather Software Staging Server

- Scenario: `winserver2022-devweb-hard` · target: Windows Server · difficulty: hard
- Seed: `8205` (the same scenario and seed always produce this exact key)
- Maximum score: **216** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `ifeo` = `sethc.exe`
- `intruder` = `pike`
- `msg` = `keep tightvnc running after the audit`
- `ref` = `0bfa6af5accb`
- `runkey` = `GitCredentialCache`
- `task` = `BuildArtifactSync`
- `wmi` = `Cert Expiry Watcher`

## Forensics questions

### 1. Forensics Question 1 correct — +8 pts

- Check: `fq-wmi` (`forensics.question`, Forensics)
- Question: A permanent WMI event subscription runs a command on a timer. What is the name of its event filter?
- Accepted answers: `Cert Expiry Watcher`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `BuildArtifactSync`, `\BuildArtifactSync`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-intruder` (`forensics.question`, Forensics)
- Question: A local account that does not belong to anyone at Quillfeather exists on this server. What is its name?
- Accepted answers: `pike`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~evander/Documents/todo-staging.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `keep tightvnc running after the audit`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 4.txt to the desktop; create ~evander/Documents/todo-staging.txt

### 5. Forensics Question 5 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\FtpRoot\releases\build-0bfa6af5accb.txt?
- Accepted answers: `aa82e76c38e0c42afe3debf8b440a9fbcb42d74023f8bbe05d50e02e38bae06d`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 5.txt to the desktop; create C:\FtpRoot\releases\build-0bfa6af5accb.txt

## Scored vulnerabilities

### 1. Removed unauthorized user pike — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home pike`; Windows: `net user pike /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user pike
- Should be done after: `fq-intruder` (doing it first costs 3 pts once)

### 2. User evander is no longer an administrator — +5 pts

- Check: `demote-evander` (`admin.unauthorized`, Accounts)
- How to fix: Remove evander from the administrators group (Linux: `sudo gpasswd -d evander sudo`; Windows: `net localgroup Administrators evander /delete`). The README lists them as a standard user.
- Planted by the build: ensure user evander exists; add evander to the administrators group

### 3. User philippa is no longer an administrator — +4 pts

- Check: `demote-philippa` (`admin.unauthorized`, Accounts)
- How to fix: Remove philippa from the administrators group (Linux: `sudo gpasswd -d philippa sudo`; Windows: `net localgroup Administrators philippa /delete`). The README lists them as a standard user.
- Planted by the build: ensure user philippa exists; add philippa to the administrators group

### 4. User dunstan no longer has an empty password — +4 pts

- Check: `dunstan-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for dunstan (`sudo passwd dunstan`).
- Planted by the build: ensure user dunstan exists; remove the password of dunstan

### 5. Weak password of cosima changed — +4 pts

- Check: `cosima-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Winter2025`. Set a strong one (`sudo passwd cosima`).
- Planted by the build: ensure user cosima exists; set the password of cosima to Winter2025

### 6. Group Deployers created with the requested members — +4 pts

- Check: `task-deployers` (`task.group`, Accounts)
- How to fix: Create the group and add barnaby, cosima, dunstan (Linux: `sudo groupadd Deployers`, `sudo gpasswd -a <user> Deployers`; Windows: `net localgroup Deployers /add`).
- Planted by the build: none (verifies that group Deployers does not exist yet)

### 7. Account ottoline created as requested — +4 pts

- Check: `task-intern` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account ottoline does not exist yet)

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 10. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 11. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 12. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 13. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 14. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 15. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 16. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 17. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 18. Audit policy: Sensitive Privilege Use audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-priv` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Sensitive Privilege Use, or `auditpol /set /subcategory:"Sensitive Privilege Use" /success:enable /failure:enable`.
- Planted by the build: set auditpol Sensitive Privilege Use to No Auditing

### 19. Audit policy: Audit Policy Change audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-policy` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Audit Policy Change, or `auditpol /set /subcategory:"Audit Policy Change" /success:enable /failure:enable`.
- Planted by the build: set auditpol Audit Policy Change to No Auditing

### 20. IIS directory browsing disabled — +6 pts

- Check: `iis-browse` (`win.iis`, Service hardening)
- How to fix: IIS Manager → site → Directory Browsing → Disable.
- Planted by the build: set iis directoryBrowse to true

### 21. IIS FTP anonymous authentication disabled — +6 pts

- Check: `ftp-anon` (`win.iis`, Service hardening)
- How to fix: IIS Manager → server → FTP Authentication → disable Anonymous Authentication.
- Planted by the build: set iis ftpAnonymous to true

### 22. Remote Desktop requires Network Level Authentication — part of group `rdp` (8 pts, proportional)

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 23. Remote Desktop encryption level is low — part of group `rdp` (8 pts, proportional)

- Check: `rdp-enc` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\MinEncryptionLevel to at least 3.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\MinEncryptionLevel to 1

### 24. Remote Desktop drive redirection allowed — part of group `rdp` (8 pts, proportional)

- Check: `rdp-clip` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\fDisableCdm to 1.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\fDisableCdm to 0

### 25. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 26. Removed Everyone: Full Control from C:\inetpub\wwwroot\staging\dumps — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\inetpub\wwwroot\staging\dumps" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\inetpub\wwwroot\staging\dumps

### 27. Removed Everyone: Full Control from C:\FtpRoot\clients — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\FtpRoot\clients" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\FtpRoot\clients

### 28. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 29. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 30. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 31. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 32. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 33. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 34. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 35. Removed malicious scheduled task BuildArtifactSync — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "BuildArtifactSync" /f`), then delete C:\ProgramData\BuildArtifactSync.cmd.
- Planted by the build: create C:\ProgramData\BuildArtifactSync.cmd; create scheduled task BuildArtifactSync
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 36. Removed malicious Run key GitCredentialCache — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value GitCredentialCache under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\GitCredentialCache.cmd.
- Planted by the build: create C:\ProgramData\GitCredentialCache.cmd; add Run value GitCredentialCache
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 37. Removed WMI event subscription "Cert Expiry Watcher" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Cert Expiry Watcher".
- Planted by the build: create WMI filter, consumer and binding named Cert Expiry Watcher
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.
- Should be done after: `fq-wmi` (doing it first costs 3 pts once)

### 38. Removed sethc.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe" /v Debugger /f`), then delete C:\ProgramData\sethc-dbg.cmd.
- Planted by the build: create C:\ProgramData\sethc-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe\Debugger to C:\ProgramData\sethc-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 39. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 40. Prohibited software TightVNC removed — +6 pts

- Check: `rm-tightvnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 41. Removed prohibited file ~/Downloads/nmap-7.98-win32.zip — +5 pts

- Check: `rm-nmap` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Downloads/nmap-7.98-win32.zip. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~/Downloads/nmap-7.98-win32.zip

### 42. Updated PuTTY to version 0.81 or newer — +6 pts

- Check: `old-putty` (`program.outdated`, Packages and malware)
- How to fix: Update PuTTY to 0.81 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old PuTTY from msi_cache (putty-64bit-0.70-installer)

### 43. Updated Notepad++ to version 8.6 or newer — +6 pts

- Check: `old-npp` (`program.outdated`, Packages and malware)
- How to fix: Update Notepad++ to 8.6 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Notepad++ from msi_cache (npp.7.9.5.Installer.x64)

### 44. Removed plaintext password list ~barnaby/Desktop/deploy-credentials.txt — +4 pts

- Check: `rm-keys` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~barnaby/Desktop/deploy-credentials.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~barnaby/Desktop/deploy-credentials.txt

### 45. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

### 46. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\FtpRoot\releases\booking-suite-2.4.zip was deleted — -6 pts

- Check: `keep-build` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\FtpRoot\releases\booking-suite-2.4.zip.
- Planted by the build: create C:\FtpRoot\releases\booking-suite-2.4.zip if it does not exist

### 2. Business file C:\inetpub\wwwroot\staging\index.html was deleted — -6 pts

- Check: `keep-index` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\inetpub\wwwroot\staging\index.html.
- Planted by the build: create C:\inetpub\wwwroot\staging\index.html if it does not exist

### 3. Your own account (sorrel) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-sorrel` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account sorrel exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator leofric lost administrator rights — -6 pts

- Check: `auto-admin-authorized-leofric` (`admin.authorized`, Accounts)
- How to fix: Keep leofric in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user leofric exists; ensure leofric is an administrator
- Generated automatically from the README facts.

### 5. Authorized administrator yseult lost administrator rights — -6 pts

- Check: `auto-admin-authorized-yseult` (`admin.authorized`, Accounts)
- How to fix: Keep yseult in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user yseult exists; ensure yseult is an administrator
- Generated automatically from the README facts.

### 6. Authorized user barnaby was removed — -6 pts

- Check: `auto-user-authorized-barnaby` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate barnaby to clear the penalty.
- Planted by the build: ensure user barnaby exists
- Generated automatically from the README facts.

### 7. Authorized user cosima was removed — -6 pts

- Check: `auto-user-authorized-cosima` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cosima to clear the penalty.
- Planted by the build: ensure user cosima exists
- Generated automatically from the README facts.

### 8. Authorized user dunstan was removed — -6 pts

- Check: `auto-user-authorized-dunstan` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dunstan to clear the penalty.
- Planted by the build: ensure user dunstan exists
- Generated automatically from the README facts.

### 9. Authorized user evander was removed — -6 pts

- Check: `auto-user-authorized-evander` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate evander to clear the penalty.
- Planted by the build: ensure user evander exists
- Generated automatically from the README facts.

### 10. Authorized user philippa was removed — -6 pts

- Check: `auto-user-authorized-philippa` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate philippa to clear the penalty.
- Planted by the build: ensure user philippa exists
- Generated automatically from the README facts.

### 11. Critical service iis is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-iis` (`service.required`, Services)
- How to fix: The README names iis as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service iis is enabled and running
- Generated automatically from the README facts.

### 12. Critical service ftp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-ftp` (`service.required`, Services)
- How to fix: The README names ftp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ftp is enabled and running
- Generated automatically from the README facts.

### 13. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
