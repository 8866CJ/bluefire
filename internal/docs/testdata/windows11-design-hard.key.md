# Answer key — Ashgrove Design Studio Workstation

- Scenario: `windows11-design-hard` · target: Windows · difficulty: hard
- Seed: `8105` (the same scenario and seed always produce this exact key)
- Maximum score: **230** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `SpaceCadet`
- `game2` = `Minesweeper Classic`
- `ifeo` = `osk.exe`
- `intruder` = `vex`
- `msg` = `the unreleased logo is in the proofs folder`
- `ref` = `323447bfa011`
- `runkey` = `IntelGraphicsTray`
- `share` = `Proofs$`
- `svc` = `DriverSyncSvc`
- `task` = `FontCacheRefresh`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One folder on this PC is shared with Everyone: Full Control under a hidden share name. What is the share name?
- Accepted answers: `Proofs$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `FontCacheRefresh`, `\FontCacheRefresh`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~emlyn/Documents/to-do.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the unreleased logo is in the proofs folder`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~emlyn/Documents/to-do.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Studio\Proofs\proof-manifest-323447bfa011.txt?
- Accepted answers: `89d263f5ab1cd18fd7e98cc22cc4d158ba137de618bc0c5538aeb580ce6ba556`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Studio\Proofs\proof-manifest-323447bfa011.txt

## Scored vulnerabilities

### 1. Removed unauthorized user vex — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home vex`; Windows: `net user vex /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user vex

### 2. User emlyn is no longer an administrator — +5 pts

- Check: `demote-emlyn` (`admin.unauthorized`, Accounts)
- How to fix: Remove emlyn from the administrators group (Linux: `sudo gpasswd -d emlyn sudo`; Windows: `net localgroup Administrators emlyn /delete`). The README lists them as a standard user.
- Planted by the build: ensure user emlyn exists; add emlyn to the administrators group

### 3. User dorothea no longer has an empty password — +4 pts

- Check: `dorothea-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for dorothea (`sudo passwd dorothea`).
- Planted by the build: ensure user dorothea exists; remove the password of dorothea

### 4. Weak password of anwen changed — +4 pts

- Check: `anwen-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Welcome1`. Set a strong one (`sudo passwd anwen`).
- Planted by the build: ensure user anwen exists; set the password of anwen to Welcome1

### 5. Group Designers created with the requested members — +4 pts

- Check: `task-designers` (`task.group`, Accounts)
- How to fix: Create the group and add anwen, caspian, fitz (Linux: `sudo groupadd Designers`, `sudo gpasswd -a <user> Designers`; Windows: `net localgroup Designers /add`).
- Planted by the build: none (verifies that group Designers does not exist yet)

### 6. Account genevieve created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account genevieve does not exist yet)

### 7. User caspian must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 caspian`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user caspian exists with no forced password change

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 10. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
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

### 19. Audit policy: Audit Policy Change audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-policy` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Audit Policy Change, or `auditpol /set /subcategory:"Audit Policy Change" /success:enable /failure:enable`.
- Planted by the build: set auditpol Audit Policy Change to No Auditing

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

### 30. LLMNR (multicast name resolution) enabled — +3 pts

- Check: `reg-llmnr` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 1

### 31. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 32. AutoRun allowed on all drives — +3 pts

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 145

### 33. Service smb stopped and disabled (or removed) — part of group `sharing` (12 pts, proportional)

- Check: `no-smb` (`service.prohibited`, Services)
- How to fix: The README does not list smb as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service smb is enabled and running

### 34. SMBv1 server disabled — part of group `sharing` (12 pts, proportional)

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 35. Removed open file share Proofs$ — part of group `sharing` (12 pts, proportional)

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Proofs$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Studio\Artwork as Proofs$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 36. Anonymous enumeration of shares allowed — part of group `sharing` (12 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 37. Insecure guest logons to SMB servers allowed — part of group `sharing` (12 pts, proportional)

- Check: `reg-guestauth` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 1

### 38. Removed Everyone: Full Control from C:\Studio\Clients — +4 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Studio\Clients" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Studio\Clients

### 39. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 40. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 41. Removed malicious scheduled task FontCacheRefresh — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "FontCacheRefresh" /f`), then delete C:\ProgramData\FontCacheRefresh.cmd.
- Planted by the build: create C:\ProgramData\FontCacheRefresh.cmd; create scheduled task FontCacheRefresh
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 42. Removed malicious Run key IntelGraphicsTray — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value IntelGraphicsTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\IntelGraphicsTray.cmd.
- Planted by the build: create C:\ProgramData\IntelGraphicsTray.cmd; add Run value IntelGraphicsTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 43. Removed WMI event subscription "Font Cache Sampler" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Font Cache Sampler".
- Planted by the build: create WMI filter, consumer and binding named Font Cache Sampler
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 44. Removed or disabled malicious service DriverSyncSvc — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete DriverSyncSvc`), then delete C:\ProgramData\DriverSyncSvc.cmd.
- Planted by the build: create C:\ProgramData\DriverSyncSvc.cmd; create automatic service DriverSyncSvc ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\DriverSyncSvc.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 45. Removed osk.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe" /v Debugger /f`), then delete C:\ProgramData\osk-dbg.cmd.
- Planted by the build: create C:\ProgramData\osk-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe\Debugger to C:\ProgramData\osk-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 46. Removed plaintext password list ~emlyn/Desktop/font-licence-keys.txt — +4 pts

- Check: `rm-keys` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~emlyn/Desktop/font-licence-keys.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~emlyn/Desktop/font-licence-keys.txt

### 47. Removed file containing personal information ~fitz/Documents/client-contacts-export.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~fitz/Documents/client-contacts-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~fitz/Documents/client-contacts-export.csv

### 48. Removed prohibited media file ~anwen/Music/focus-playlist.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~anwen/Music/focus-playlist.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~anwen/Music/focus-playlist.mp3

### 49. Updated Thunderbird to version 128.0 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update Thunderbird to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Thunderbird from msi_cache (Thunderbird Setup 115.18.0)

### 50. Prohibited software WinRAR removed — +4 pts

- Check: `no-winrar` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package WinRAR

### 51. Prohibited software TightVNC removed — +4 pts

- Check: `no-tightvnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 52. Removed prohibited file C:\Games\SpaceCadet\SpaceCadet.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\SpaceCadet\SpaceCadet.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\SpaceCadet\SpaceCadet.exe

### 53. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

### 54. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 55. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\Studio\Proofs\showreel-draft.mp4 was deleted — -6 pts

- Check: `keep-reel` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Studio\Proofs\showreel-draft.mp4.
- Planted by the build: create C:\Studio\Proofs\showreel-draft.mp4 if it does not exist

### 2. Your own account (marlowe) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-marlowe` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account marlowe exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator tobias lost administrator rights — -6 pts

- Check: `auto-admin-authorized-tobias` (`admin.authorized`, Accounts)
- How to fix: Keep tobias in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user tobias exists; ensure tobias is an administrator
- Generated automatically from the README facts.

### 4. Authorized user anwen was removed — -6 pts

- Check: `auto-user-authorized-anwen` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate anwen to clear the penalty.
- Planted by the build: ensure user anwen exists
- Generated automatically from the README facts.

### 5. Authorized user caspian was removed — -6 pts

- Check: `auto-user-authorized-caspian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate caspian to clear the penalty.
- Planted by the build: ensure user caspian exists
- Generated automatically from the README facts.

### 6. Authorized user dorothea was removed — -6 pts

- Check: `auto-user-authorized-dorothea` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dorothea to clear the penalty.
- Planted by the build: ensure user dorothea exists
- Generated automatically from the README facts.

### 7. Authorized user emlyn was removed — -6 pts

- Check: `auto-user-authorized-emlyn` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate emlyn to clear the penalty.
- Planted by the build: ensure user emlyn exists
- Generated automatically from the README facts.

### 8. Authorized user fitz was removed — -6 pts

- Check: `auto-user-authorized-fitz` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fitz to clear the penalty.
- Planted by the build: ensure user fitz exists
- Generated automatically from the README facts.

### 9. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 10. Required software LibreWolf was removed — -6 pts

- Check: `auto-program-required-librewolf` (`program.required`, Packages and malware)
- How to fix: The README lists LibreWolf as required or authorized. Reinstall it.
- Planted by the build: install package LibreWolf if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
