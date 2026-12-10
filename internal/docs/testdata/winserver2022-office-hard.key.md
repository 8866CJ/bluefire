# Answer key — Penhallow & Reeve Accountants Back-Office Server

- Scenario: `winserver2022-office-hard` · target: Windows Server · difficulty: hard
- Seed: `8205` (the same scenario and seed always produce this exact key)
- Maximum score: **219** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `SpaceCadet`
- `game2` = `Chess Titans`
- `intruder` = `pike`
- `msg` = `clear the sent items when done`
- `ref` = `0bfa6af5accb`
- `runkey` = `MailSyncLoader`
- `startup` = `mail-warmup.cmd`
- `svc` = `MailCacheSvc`
- `task` = `MailIndexRefresh`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `MailIndexRefresh`, `\MailIndexRefresh`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-startup` (`forensics.question`, Forensics)
- Question: A script in the all-users Startup folder runs at every logon. What is the file's name, with its extension?
- Accepted answers: `mail-warmup.cmd`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~daphne/Documents/phish-followup.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `clear the sent items when done`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~daphne/Documents/phish-followup.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\ClientFiles\Filings\filing-index-0bfa6af5accb.txt?
- Accepted answers: `4bd943bc3801391494b8c7dcf8c639372bf75ba6a63a5a07bbf46ede216ada74`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\ClientFiles\Filings\filing-index-0bfa6af5accb.txt

## Scored vulnerabilities

### 1. Removed unauthorized user pike — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home pike`; Windows: `net user pike /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user pike

### 2. User asher is no longer an administrator — +5 pts

- Check: `demote-asher` (`admin.unauthorized`, Accounts)
- How to fix: Remove asher from the administrators group (Linux: `sudo gpasswd -d asher sudo`; Windows: `net localgroup Administrators asher /delete`). The README lists them as a standard user.
- Planted by the build: ensure user asher exists; add asher to the administrators group

### 3. User emrys is no longer an administrator — +4 pts

- Check: `demote-emrys` (`admin.unauthorized`, Accounts)
- How to fix: Remove emrys from the administrators group (Linux: `sudo gpasswd -d emrys sudo`; Windows: `net localgroup Administrators emrys /delete`). The README lists them as a standard user.
- Planted by the build: ensure user emrys exists; add emrys to the administrators group

### 4. User brynn no longer has an empty password — +4 pts

- Check: `brynn-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for brynn (`sudo passwd brynn`).
- Planted by the build: ensure user brynn exists; remove the password of brynn

### 5. Weak password of clement changed — +4 pts

- Check: `clement-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `accounts1`. Set a strong one (`sudo passwd clement`).
- Planted by the build: ensure user clement exists; set the password of clement to accounts1

### 6. Group TaxTeam created with the requested members — +4 pts

- Check: `task-tax` (`task.group`, Accounts)
- How to fix: Create the group and add asher, daphne, florian (Linux: `sudo groupadd TaxTeam`, `sudo gpasswd -a <user> TaxTeam`; Windows: `net localgroup TaxTeam /add`).
- Planted by the build: none (verifies that group TaxTeam does not exist yet)

### 7. User brynn must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 brynn`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user brynn exists with no forced password change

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

### 18. Audit policy: File System audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-file` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File System, or `auditpol /set /subcategory:"File System" /success:enable /failure:enable`.
- Planted by the build: set auditpol File System to No Auditing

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

### 23. Anonymous enumeration of SAM accounts allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-anonsam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 0

### 24. AutoPlay and AutoRun enabled on all drives — part of group `smbhard` (12 pts, proportional)

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 0

### 25. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 26. SmartScreen enabled — +4 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 27. Removed Everyone: Full Control from C:\ClientFiles\Payroll — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\ClientFiles\Payroll" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\ClientFiles\Payroll

### 28. Removed Everyone: Full Control from C:\ClientFiles\Tax Returns — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\ClientFiles\Tax Returns" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\ClientFiles\Tax Returns

### 29. Removed open file share ClientDrop$ — +5 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share ClientDrop$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\ClientFiles\Inbox as ClientDrop$ with Everyone: Full

### 30. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 31. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 32. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 33. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 34. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 35. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 36. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 37. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 38. Removed malicious scheduled task MailIndexRefresh — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "MailIndexRefresh" /f`), then delete C:\ProgramData\MailIndexRefresh.cmd.
- Planted by the build: create C:\ProgramData\MailIndexRefresh.cmd; create scheduled task MailIndexRefresh
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 39. Removed startup-folder script mail-warmup.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\mail-warmup.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\mail-warmup.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.
- Should be done after: `fq-startup` (doing it first costs 3 pts once)

### 40. Removed malicious Run key MailSyncLoader — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value MailSyncLoader under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\MailSyncLoader.cmd.
- Planted by the build: create C:\ProgramData\MailSyncLoader.cmd; add Run value MailSyncLoader
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 41. Removed or disabled malicious service MailCacheSvc — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete MailCacheSvc`), then delete C:\ProgramData\MailCacheSvc.cmd.
- Planted by the build: create C:\ProgramData\MailCacheSvc.cmd; create automatic service MailCacheSvc ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\MailCacheSvc.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 42. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 43. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 44. Updated LibreOffice to version 24.2 or newer — +7 pts

- Check: `old-office` (`program.outdated`, Packages and malware)
- How to fix: Update LibreOffice to 24.2 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old LibreOffice from msi_cache (LibreOffice_7.6.7.2_Win_x86-64)

### 45. Updated Thunderbird to version 128.0 or newer — +7 pts

- Check: `old-mail` (`program.outdated`, Packages and malware)
- How to fix: Update Thunderbird to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Thunderbird from msi_cache (Thunderbird Setup 115.18.0)

### 46. Removed plaintext password list ~florian/Desktop/client-portal-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~florian/Desktop/client-portal-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~florian/Desktop/client-portal-logins.txt

### 47. Removed file containing personal information ~brynn/Documents/client-ssn-list.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~brynn/Documents/client-ssn-list.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~brynn/Documents/client-ssn-list.csv

### 48. Removed prohibited media file ~emrys/Music/office-playlist.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~emrys/Music/office-playlist.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~emrys/Music/office-playlist.mp3

### 49. Removed prohibited file C:\Games\SpaceCadet\SpaceCadet.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\SpaceCadet\SpaceCadet.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\SpaceCadet\SpaceCadet.exe

### 50. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

## Penalties (things that must not be broken)

### 1. Business file C:\ClientFiles\Filings\client-onboarding-walkthrough.mp4 was deleted — -6 pts

- Check: `keep-training` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\ClientFiles\Filings\client-onboarding-walkthrough.mp4.
- Planted by the build: create C:\ClientFiles\Filings\client-onboarding-walkthrough.mp4 if it does not exist

### 2. Your own account (ismay) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-ismay` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account ismay exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator leofric lost administrator rights — -6 pts

- Check: `auto-admin-authorized-leofric` (`admin.authorized`, Accounts)
- How to fix: Keep leofric in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user leofric exists; ensure leofric is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator marigold lost administrator rights — -6 pts

- Check: `auto-admin-authorized-marigold` (`admin.authorized`, Accounts)
- How to fix: Keep marigold in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user marigold exists; ensure marigold is an administrator
- Generated automatically from the README facts.

### 5. Authorized user asher was removed — -6 pts

- Check: `auto-user-authorized-asher` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate asher to clear the penalty.
- Planted by the build: ensure user asher exists
- Generated automatically from the README facts.

### 6. Authorized user brynn was removed — -6 pts

- Check: `auto-user-authorized-brynn` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate brynn to clear the penalty.
- Planted by the build: ensure user brynn exists
- Generated automatically from the README facts.

### 7. Authorized user clement was removed — -6 pts

- Check: `auto-user-authorized-clement` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate clement to clear the penalty.
- Planted by the build: ensure user clement exists
- Generated automatically from the README facts.

### 8. Authorized user daphne was removed — -6 pts

- Check: `auto-user-authorized-daphne` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate daphne to clear the penalty.
- Planted by the build: ensure user daphne exists
- Generated automatically from the README facts.

### 9. Authorized user emrys was removed — -6 pts

- Check: `auto-user-authorized-emrys` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate emrys to clear the penalty.
- Planted by the build: ensure user emrys exists
- Generated automatically from the README facts.

### 10. Authorized user florian was removed — -6 pts

- Check: `auto-user-authorized-florian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate florian to clear the penalty.
- Planted by the build: ensure user florian exists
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

### 13. Required software Google Chrome was removed — -6 pts

- Check: `auto-program-required-google-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Google Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Google Chrome if missing
- Generated automatically from the README facts.

### 14. Required software WinRAR was removed — -6 pts

- Check: `auto-program-required-winrar` (`program.required`, Packages and malware)
- How to fix: The README lists WinRAR as required or authorized. Reinstall it.
- Planted by the build: install package WinRAR if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
