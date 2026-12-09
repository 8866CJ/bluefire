# Answer key — Fernhollow Tax & Bookkeeping Front Office

- Scenario: `windows11-tax-hard` · target: Windows · difficulty: hard
- Seed: `8101` (the same scenario and seed always produce this exact key)
- Maximum score: **209** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Solitaire Deluxe`
- `game2` = `Chess Titans`
- `intruder` = `pike`
- `lname` = `DiagnosticsPolicyRefresh`
- `msg` = `send the refund change form to my gmail`
- `port` = `5555`
- `ref` = `5fdcde347c2c`
- `runkey` = `RealtekAudioHelper`
- `share` = `Scans$`
- `svc` = `DeviceMetadataSvc`
- `task` = `AdobeAcrobatSyncHelper`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `AdobeAcrobatSyncHelper`, `\AdobeAcrobatSyncHelper`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One folder on this PC is shared with Everyone: Full Control. What is the share name?
- Accepted answers: `Scans$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~osric/Documents/handover-notes.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `send the refund change form to my gmail`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~osric/Documents/handover-notes.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\ClientFiles\efile-batch-5fdcde347c2c.csv?
- Accepted answers: `335a93ab24c005f2e3fff43a631a274230b8cfbc90399c79f6f95ffc58e60d48`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\ClientFiles\efile-batch-5fdcde347c2c.csv

## Scored vulnerabilities

### 1. Removed unauthorized user pike — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home pike`; Windows: `net user pike /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user pike

### 2. User cal is no longer an administrator — +5 pts

- Check: `demote-cal` (`admin.unauthorized`, Accounts)
- How to fix: Remove cal from the administrators group (Linux: `sudo gpasswd -d cal sudo`; Windows: `net localgroup Administrators cal /delete`). The README lists them as a standard user.
- Planted by the build: ensure user cal exists; add cal to the administrators group

### 3. User dorrit no longer has an empty password — +4 pts

- Check: `dorrit-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for dorrit (`sudo passwd dorrit`).
- Planted by the build: ensure user dorrit exists; remove the password of dorrit

### 4. Weak password of emeric changed — +4 pts

- Check: `emeric-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Password1`. Set a strong one (`sudo passwd emeric`).
- Planted by the build: ensure user emeric exists; set the password of emeric to Password1

### 5. Group Preparers created with the requested members — +4 pts

- Check: `task-preparers` (`task.group`, Accounts)
- How to fix: Create the group and add bettany, cal, fen (Linux: `sudo groupadd Preparers`, `sudo gpasswd -a <user> Preparers`; Windows: `net localgroup Preparers /add`).
- Planted by the build: none (verifies that group Preparers does not exist yet)

### 6. Account gwendolyn created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account gwendolyn does not exist yet)

### 7. User fen must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 fen`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user fen exists with no forced password change

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 10. Security policy: Minimum password length is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 10.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 11. Security policy: Enforce password history is at least 5 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 5.
- Planted by the build: set secpol PasswordHistorySize to 0

### 12. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 13. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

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

### 18. Audit policy: Security Group Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-groups` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Security Group Management, or `auditpol /set /subcategory:"Security Group Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol Security Group Management to No Auditing

### 19. Audit policy: Account Lockout audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-lockout` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Account Lockout, or `auditpol /set /subcategory:"Account Lockout" /success:enable /failure:enable`.
- Planted by the build: set auditpol Account Lockout to No Auditing

### 20. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 21. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 22. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 23. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 24. Real-time protection turned off by policy — +5 pts

- Check: `defender-rt` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 1

### 25. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 26. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 27. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 28. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 29. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 30. LM password hashes are stored — +3 pts

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 31. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 32. AutoRun allowed on all drives — +3 pts

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 145

### 33. Removed malicious scheduled task AdobeAcrobatSyncHelper — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "AdobeAcrobatSyncHelper" /f`), then delete C:\ProgramData\AdobeAcrobatSyncHelper.cmd.
- Planted by the build: create C:\ProgramData\AdobeAcrobatSyncHelper.cmd; create scheduled task AdobeAcrobatSyncHelper
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 34. Removed malicious Run key RealtekAudioHelper — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value RealtekAudioHelper under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\RealtekAudioHelper.cmd.
- Planted by the build: create C:\ProgramData\RealtekAudioHelper.cmd; add Run value RealtekAudioHelper
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 35. Removed WMI event subscription "Display Color Calibration" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Display Color Calibration".
- Planted by the build: create WMI filter, consumer and binding named Display Color Calibration
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 36. Removed or disabled malicious service DeviceMetadataSvc — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete DeviceMetadataSvc`), then delete C:\ProgramData\DeviceMetadataSvc.cmd.
- Planted by the build: create C:\ProgramData\DeviceMetadataSvc.cmd; create automatic service DeviceMetadataSvc ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\DeviceMetadataSvc.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 37. Removed backdoor listener on port 5555 (task DiagnosticsPolicyRefresh) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :5555` shows the process; stop it, `schtasks /delete /tn "DiagnosticsPolicyRefresh" /f`, and delete C:\ProgramData\DiagnosticsPolicyRefresh.ps1.
- Planted by the build: create C:\ProgramData\DiagnosticsPolicyRefresh.ps1; create boot task DiagnosticsPolicyRefresh (SYSTEM) running it; start the task so it listens on 127.0.0.1:5555
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.

### 38. Removed open file share Scans$ — +5 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Scans$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Shared\Old as Scans$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 39. Removed Everyone: Full Control from C:\ClientFiles\Archive — +4 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\ClientFiles\Archive" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\ClientFiles\Archive

### 40. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 41. Service upnp stopped and disabled (or removed) — +3 pts

- Check: `no-upnp` (`service.prohibited`, Services)
- How to fix: The README does not list upnp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service upnp is enabled and running

### 42. Removed plaintext password list ~cal/Desktop/irs-portal-logins.txt — +4 pts

- Check: `rm-logins` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~cal/Desktop/irs-portal-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~cal/Desktop/irs-portal-logins.txt

### 43. Removed prohibited media file ~bettany/Music/beach-mix.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~bettany/Music/beach-mix.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~bettany/Music/beach-mix.mp3

### 44. Updated Firefox to version 128.0 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update Firefox to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Firefox from msi_cache (Firefox Setup 102.15.0esr)

### 45. Removed prohibited file C:\Games\Solitaire Deluxe\Solitaire Deluxe.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Solitaire Deluxe\Solitaire Deluxe.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Solitaire Deluxe\Solitaire Deluxe.exe

### 46. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

### 47. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

### 48. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\ClientFiles\intake-call-recording.mp3 was deleted — -6 pts

- Check: `keep-call` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\ClientFiles\intake-call-recording.mp3.
- Planted by the build: create C:\ClientFiles\intake-call-recording.mp3 if it does not exist

### 2. Your own account (juniper) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-juniper` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account juniper exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator maren lost administrator rights — -6 pts

- Check: `auto-admin-authorized-maren` (`admin.authorized`, Accounts)
- How to fix: Keep maren in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user maren exists; ensure maren is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator osric lost administrator rights — -6 pts

- Check: `auto-admin-authorized-osric` (`admin.authorized`, Accounts)
- How to fix: Keep osric in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user osric exists; ensure osric is an administrator
- Generated automatically from the README facts.

### 5. Authorized user bettany was removed — -6 pts

- Check: `auto-user-authorized-bettany` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bettany to clear the penalty.
- Planted by the build: ensure user bettany exists
- Generated automatically from the README facts.

### 6. Authorized user cal was removed — -6 pts

- Check: `auto-user-authorized-cal` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cal to clear the penalty.
- Planted by the build: ensure user cal exists
- Generated automatically from the README facts.

### 7. Authorized user dorrit was removed — -6 pts

- Check: `auto-user-authorized-dorrit` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dorrit to clear the penalty.
- Planted by the build: ensure user dorrit exists
- Generated automatically from the README facts.

### 8. Authorized user emeric was removed — -6 pts

- Check: `auto-user-authorized-emeric` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate emeric to clear the penalty.
- Planted by the build: ensure user emeric exists
- Generated automatically from the README facts.

### 9. Authorized user fen was removed — -6 pts

- Check: `auto-user-authorized-fen` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fen to clear the penalty.
- Planted by the build: ensure user fen exists
- Generated automatically from the README facts.

### 10. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 11. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 12. Required software VLC was removed — -6 pts

- Check: `auto-program-required-vlc` (`program.required`, Packages and malware)
- How to fix: The README lists VLC as required or authorized. Reinstall it.
- Planted by the build: install package VLC if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
