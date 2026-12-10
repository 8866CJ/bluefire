# Answer key — Ashgrove Fresh Produce Supplier Exchange Server

- Scenario: `winserver2022-ftp-hard` · target: Windows Server · difficulty: hard
- Seed: `8204` (the same scenario and seed always produce this exact key)
- Maximum score: **224** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Minesweeper Classic`
- `ifeo` = `sethc.exe`
- `intruder` = `nyx`
- `msg` = `mirror the grower price lists to the other box`
- `ref` = `30f4b6fe3b19`
- `runkey` = `TransferAgent`
- `share` = `GrowerDrop$`
- `svc` = `StorageSyncAssist`
- `wmi` = `Disk Latency Sampler`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One folder is shared with Everyone: Full Control under a hidden share name. What is the share name?
- Accepted answers: `GrowerDrop$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-svc` (`forensics.question`, Forensics)
- Question: An unknown auto-start service runs a script from C:\ProgramData. What is the service's name?
- Accepted answers: `StorageSyncAssist`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~caspian/Documents/todo.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `mirror the grower price lists to the other box`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~caspian/Documents/todo.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\SupplierExchange\Growers\price-list-30f4b6fe3b19.txt?
- Accepted answers: `4348d860dc560db05fb06f1e18fb5d145e11683a14c6286bcba890aec57eab27`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\SupplierExchange\Growers\price-list-30f4b6fe3b19.txt

## Scored vulnerabilities

### 1. Removed unauthorized user nyx — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home nyx`; Windows: `net user nyx /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user nyx

### 2. User bethan is no longer an administrator — +5 pts

- Check: `demote-bethan` (`admin.unauthorized`, Accounts)
- How to fix: Remove bethan from the administrators group (Linux: `sudo gpasswd -d bethan sudo`; Windows: `net localgroup Administrators bethan /delete`). The README lists them as a standard user.
- Planted by the build: ensure user bethan exists; add bethan to the administrators group

### 3. User fergus is no longer an administrator — +4 pts

- Check: `demote-fergus` (`admin.unauthorized`, Accounts)
- How to fix: Remove fergus from the administrators group (Linux: `sudo gpasswd -d fergus sudo`; Windows: `net localgroup Administrators fergus /delete`). The README lists them as a standard user.
- Planted by the build: ensure user fergus exists; add fergus to the administrators group

### 4. User ansel no longer has an empty password — +4 pts

- Check: `ansel-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for ansel (`sudo passwd ansel`).
- Planted by the build: ensure user ansel exists; remove the password of ansel

### 5. Weak password of edith changed — +4 pts

- Check: `edith-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Welcome1`. Set a strong one (`sudo passwd edith`).
- Planted by the build: ensure user edith exists; set the password of edith to Welcome1

### 6. Group Purchasing created with the requested members — +4 pts

- Check: `task-purchasing` (`task.group`, Accounts)
- How to fix: Create the group and add ansel, caspian, delwyn (Linux: `sudo groupadd Purchasing`, `sudo gpasswd -a <user> Purchasing`; Windows: `net localgroup Purchasing /add`).
- Planted by the build: none (verifies that group Purchasing does not exist yet)

### 7. Account ottoline created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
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

### 18. Audit policy: File Share audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-share` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File Share, or `auditpol /set /subcategory:"File Share" /success:enable /failure:enable`.
- Planted by the build: set auditpol File Share to No Auditing

### 19. IIS FTP anonymous authentication disabled — +8 pts

- Check: `ftp-anon` (`win.iis`, Service hardening)
- How to fix: IIS Manager → server → FTP Authentication → disable Anonymous Authentication.
- Planted by the build: set iis ftpAnonymous to true

### 20. Removed open file share GrowerDrop$ — +6 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share GrowerDrop$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\SupplierExchange\Archive as GrowerDrop$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 21. Removed Everyone: Full Control from C:\SupplierExchange\Contracts — +5 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\SupplierExchange\Contracts" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\SupplierExchange\Contracts

### 22. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 23. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 24. SMB server does not require signing — part of group `netsec` (12 pts, proportional)

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 25. Anonymous enumeration of shares allowed — part of group `netsec` (12 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 26. LAN Manager authentication level allows LM/NTLMv1 — part of group `netsec` (12 pts, proportional)

- Check: `reg-ntlm` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 1

### 27. LM password hashes are stored — part of group `netsec` (12 pts, proportional)

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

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

### 33. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 34. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 35. Removed WMI event subscription "Disk Latency Sampler" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Disk Latency Sampler".
- Planted by the build: create WMI filter, consumer and binding named Disk Latency Sampler
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 36. Removed or disabled malicious service StorageSyncAssist — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete StorageSyncAssist`), then delete C:\ProgramData\StorageSyncAssist.cmd.
- Planted by the build: create C:\ProgramData\StorageSyncAssist.cmd; create automatic service StorageSyncAssist ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\StorageSyncAssist.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).
- Should be done after: `fq-svc` (doing it first costs 3 pts once)

### 37. Removed sethc.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe" /v Debugger /f`), then delete C:\ProgramData\sethc-dbg.cmd.
- Planted by the build: create C:\ProgramData\sethc-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\sethc.exe\Debugger to C:\ProgramData\sethc-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 38. Removed malicious Run key TransferAgent — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value TransferAgent under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\TransferAgent.cmd.
- Planted by the build: create C:\ProgramData\TransferAgent.cmd; add Run value TransferAgent
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 39. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 40. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 41. Prohibited software FileZilla Server removed — +7 pts

- Check: `no-filezilla` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package FileZilla Server

### 42. Prohibited software qBittorrent removed — +5 pts

- Check: `no-torrent` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 43. Removed prohibited file ~/Downloads/nmap-7.98-win32.zip — +5 pts

- Check: `no-nmap` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Downloads/nmap-7.98-win32.zip. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~/Downloads/nmap-7.98-win32.zip

### 44. Removed plaintext password list ~delwyn/Desktop/grower-ftp-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~delwyn/Desktop/grower-ftp-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~delwyn/Desktop/grower-ftp-logins.txt

### 45. Removed file containing personal information ~edith/Documents/grower-bank-details.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~edith/Documents/grower-bank-details.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~edith/Documents/grower-bank-details.csv

### 46. Removed prohibited media file ~fergus/Videos/match-highlights.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~fergus/Videos/match-highlights.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~fergus/Videos/match-highlights.mp4

### 47. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 48. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

## Penalties (things that must not be broken)

### 1. Business file C:\SupplierExchange\Growers\harvest-season-tour.mp4 was deleted — -6 pts

- Check: `keep-prices` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\SupplierExchange\Growers\harvest-season-tour.mp4.
- Planted by the build: create C:\SupplierExchange\Growers\harvest-season-tour.mp4 if it does not exist

### 2. Your own account (wren) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-wren` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wren exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator osric lost administrator rights — -6 pts

- Check: `auto-admin-authorized-osric` (`admin.authorized`, Accounts)
- How to fix: Keep osric in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user osric exists; ensure osric is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator philippa lost administrator rights — -6 pts

- Check: `auto-admin-authorized-philippa` (`admin.authorized`, Accounts)
- How to fix: Keep philippa in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user philippa exists; ensure philippa is an administrator
- Generated automatically from the README facts.

### 5. Authorized user ansel was removed — -6 pts

- Check: `auto-user-authorized-ansel` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ansel to clear the penalty.
- Planted by the build: ensure user ansel exists
- Generated automatically from the README facts.

### 6. Authorized user bethan was removed — -6 pts

- Check: `auto-user-authorized-bethan` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bethan to clear the penalty.
- Planted by the build: ensure user bethan exists
- Generated automatically from the README facts.

### 7. Authorized user caspian was removed — -6 pts

- Check: `auto-user-authorized-caspian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate caspian to clear the penalty.
- Planted by the build: ensure user caspian exists
- Generated automatically from the README facts.

### 8. Authorized user delwyn was removed — -6 pts

- Check: `auto-user-authorized-delwyn` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate delwyn to clear the penalty.
- Planted by the build: ensure user delwyn exists
- Generated automatically from the README facts.

### 9. Authorized user edith was removed — -6 pts

- Check: `auto-user-authorized-edith` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate edith to clear the penalty.
- Planted by the build: ensure user edith exists
- Generated automatically from the README facts.

### 10. Authorized user fergus was removed — -6 pts

- Check: `auto-user-authorized-fergus` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fergus to clear the penalty.
- Planted by the build: ensure user fergus exists
- Generated automatically from the README facts.

### 11. Critical service ftp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-ftp` (`service.required`, Services)
- How to fix: The README names ftp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ftp is enabled and running
- Generated automatically from the README facts.

### 12. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
