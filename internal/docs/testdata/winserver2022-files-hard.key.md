# Answer key — Corrin & Vale Architects File Server

- Scenario: `winserver2022-files-hard` · target: Windows Server · difficulty: hard
- Seed: `8202` (the same scenario and seed always produce this exact key)
- Maximum score: **218** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `SpaceCadet`
- `game2` = `Minesweeper Classic`
- `ifeo` = `osk.exe`
- `intruder` = `corvin`
- `msg` = `the plotter share has no password`
- `ref` = `b6b268a75eb5`
- `runkey` = `DWGTrueViewHelper`
- `share` = `Drawings$`
- `svc` = `WinUpdateHelper`
- `task` = `PlotterQueueHelper`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One folder is shared with Everyone: Full Control under a hidden share name. What is the share name?
- Accepted answers: `Drawings$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `PlotterQueueHelper`, `\PlotterQueueHelper`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~ivo/Documents/notes.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the plotter share has no password`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~ivo/Documents/notes.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Projects\Submissions\sheet-index-b6b268a75eb5.txt?
- Accepted answers: `1190cfd159367b9bc6798793d74d3f396cae389f8b521080916b5166aeaa8299`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Projects\Submissions\sheet-index-b6b268a75eb5.txt

## Scored vulnerabilities

### 1. Removed unauthorized user corvin — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home corvin`; Windows: `net user corvin /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user corvin

### 2. User ivo is no longer an administrator — +5 pts

- Check: `demote-ivo` (`admin.unauthorized`, Accounts)
- How to fix: Remove ivo from the administrators group (Linux: `sudo gpasswd -d ivo sudo`; Windows: `net localgroup Administrators ivo /delete`). The README lists them as a standard user.
- Planted by the build: ensure user ivo exists; add ivo to the administrators group

### 3. User ezra is no longer an administrator — +4 pts

- Check: `demote-ezra` (`admin.unauthorized`, Accounts)
- How to fix: Remove ezra from the administrators group (Linux: `sudo gpasswd -d ezra sudo`; Windows: `net localgroup Administrators ezra /delete`). The README lists them as a standard user.
- Planted by the build: ensure user ezra exists; add ezra to the administrators group

### 4. User anouk no longer has an empty password — +4 pts

- Check: `anouk-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for anouk (`sudo passwd anouk`).
- Planted by the build: ensure user anouk exists; remove the password of anouk

### 5. Weak password of barnaby changed — +4 pts

- Check: `barnaby-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `architect`. Set a strong one (`sudo passwd barnaby`).
- Planted by the build: ensure user barnaby exists; set the password of barnaby to architect

### 6. Group Drafters created with the requested members — +4 pts

- Check: `task-drafters` (`task.group`, Accounts)
- How to fix: Create the group and add delphine, ivo, solenne (Linux: `sudo groupadd Drafters`, `sudo gpasswd -a <user> Drafters`; Windows: `net localgroup Drafters /add`).
- Planted by the build: none (verifies that group Drafters does not exist yet)

### 7. Account octavia created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account octavia does not exist yet)

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 10. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 11. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 12. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 13. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 14. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 15. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 16. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 17. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 18. Audit policy: File Share audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-share` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File Share, or `auditpol /set /subcategory:"File Share" /success:enable /failure:enable`.
- Planted by the build: set auditpol File Share to No Auditing

### 19. Audit policy: Security Group Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-groups` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Security Group Management, or `auditpol /set /subcategory:"Security Group Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol Security Group Management to No Auditing

### 20. Audit policy: Audit Policy Change audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-policy` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Audit Policy Change, or `auditpol /set /subcategory:"Audit Policy Change" /success:enable /failure:enable`.
- Planted by the build: set auditpol Audit Policy Change to No Auditing

### 21. SMBv1 server disabled — part of group `smbhard` (12 pts, proportional)

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 22. SMB server does not require signing — part of group `smbhard` (12 pts, proportional)

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 23. Anonymous enumeration of shares allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 24. Insecure guest logons to SMB servers allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-guestauth` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 1

### 25. Removed open file share Drawings$ — +6 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Drawings$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Projects\Archive as Drawings$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 26. Removed Everyone: Full Control from C:\Projects\Contracts — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Projects\Contracts" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Projects\Contracts

### 27. Removed Everyone: Full Control from C:\Projects\HR — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Projects\HR" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Projects\HR

### 28. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 29. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 30. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 31. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 32. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 33. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 34. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 35. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 36. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 37. Removed malicious scheduled task PlotterQueueHelper — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "PlotterQueueHelper" /f`), then delete C:\ProgramData\PlotterQueueHelper.cmd.
- Planted by the build: create C:\ProgramData\PlotterQueueHelper.cmd; create scheduled task PlotterQueueHelper
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 38. Removed malicious Run key DWGTrueViewHelper — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value DWGTrueViewHelper under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\DWGTrueViewHelper.cmd.
- Planted by the build: create C:\ProgramData\DWGTrueViewHelper.cmd; add Run value DWGTrueViewHelper
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 39. Removed WMI event subscription "Print Queue Watcher" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Print Queue Watcher".
- Planted by the build: create WMI filter, consumer and binding named Print Queue Watcher
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 40. Removed or disabled malicious service WinUpdateHelper — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete WinUpdateHelper`), then delete C:\ProgramData\WinUpdateHelper.cmd.
- Planted by the build: create C:\ProgramData\WinUpdateHelper.cmd; create automatic service WinUpdateHelper ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\WinUpdateHelper.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 41. Removed osk.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe" /v Debugger /f`), then delete C:\ProgramData\osk-dbg.cmd.
- Planted by the build: create C:\ProgramData\osk-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe\Debugger to C:\ProgramData\osk-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 42. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 43. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 44. Removed plaintext password list ~delphine/Downloads/dwg-viewer-update-keys.txt — +4 pts

- Check: `rm-viewer` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~delphine/Downloads/dwg-viewer-update-keys.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~delphine/Downloads/dwg-viewer-update-keys.txt

### 45. Removed prohibited media file ~solenne/Music/studio-playlist.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~solenne/Music/studio-playlist.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~solenne/Music/studio-playlist.mp3

### 46. Updated Firefox to version 128.0 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update Firefox to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Firefox from msi_cache (Firefox Setup 102.15.0esr)

### 47. Removed prohibited file C:\Games\SpaceCadet\SpaceCadet.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\SpaceCadet\SpaceCadet.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\SpaceCadet\SpaceCadet.exe

### 48. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

### 49. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 50. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\Projects\Submissions\site-walkthrough.mp4 was deleted — -6 pts

- Check: `keep-walkthrough` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Projects\Submissions\site-walkthrough.mp4.
- Planted by the build: create C:\Projects\Submissions\site-walkthrough.mp4 if it does not exist

### 2. Your own account (rowan) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-rowan` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account rowan exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator celestine lost administrator rights — -6 pts

- Check: `auto-admin-authorized-celestine` (`admin.authorized`, Accounts)
- How to fix: Keep celestine in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user celestine exists; ensure celestine is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator magnus lost administrator rights — -6 pts

- Check: `auto-admin-authorized-magnus` (`admin.authorized`, Accounts)
- How to fix: Keep magnus in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user magnus exists; ensure magnus is an administrator
- Generated automatically from the README facts.

### 5. Authorized user anouk was removed — -6 pts

- Check: `auto-user-authorized-anouk` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate anouk to clear the penalty.
- Planted by the build: ensure user anouk exists
- Generated automatically from the README facts.

### 6. Authorized user barnaby was removed — -6 pts

- Check: `auto-user-authorized-barnaby` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate barnaby to clear the penalty.
- Planted by the build: ensure user barnaby exists
- Generated automatically from the README facts.

### 7. Authorized user delphine was removed — -6 pts

- Check: `auto-user-authorized-delphine` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate delphine to clear the penalty.
- Planted by the build: ensure user delphine exists
- Generated automatically from the README facts.

### 8. Authorized user ezra was removed — -6 pts

- Check: `auto-user-authorized-ezra` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ezra to clear the penalty.
- Planted by the build: ensure user ezra exists
- Generated automatically from the README facts.

### 9. Authorized user ivo was removed — -6 pts

- Check: `auto-user-authorized-ivo` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ivo to clear the penalty.
- Planted by the build: ensure user ivo exists
- Generated automatically from the README facts.

### 10. Authorized user solenne was removed — -6 pts

- Check: `auto-user-authorized-solenne` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate solenne to clear the penalty.
- Planted by the build: ensure user solenne exists
- Generated automatically from the README facts.

### 11. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 12. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 13. Critical service spooler is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-spooler` (`service.required`, Services)
- How to fix: The README names spooler as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service spooler is enabled and running
- Generated automatically from the README facts.

### 14. Required software VLC was removed — -6 pts

- Check: `auto-program-required-vlc` (`program.required`, Packages and malware)
- How to fix: The README lists VLC as required or authorized. Reinstall it.
- Planted by the build: install package VLC if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
