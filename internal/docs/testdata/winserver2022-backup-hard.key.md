# Answer key — Ashgrove & Pell Solicitors Backup Server

- Scenario: `winserver2022-backup-hard` · target: Windows Server · difficulty: hard
- Seed: `8203` (the same scenario and seed always produce this exact key)
- Maximum score: **218** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `ifeo` = `osk.exe`
- `intruder` = `tarn`
- `msg` = `the client list is on the usb stick`
- `ref` = `bcee070c5002`
- `sfile` = `catalog-sync.cmd`
- `share` = `OffsiteCopy$`
- `svc` = `VolumeShadowAssist`
- `task` = `BackupCatalogSync`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One archive folder is shared with Everyone: Full Control under a hidden share name. What is the share name?
- Accepted answers: `OffsiteCopy$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `BackupCatalogSync`, `\BackupCatalogSync`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-intruder` (`forensics.question`, Forensics)
- Question: A local account that is not on the staff list exists on this server. What is its name?
- Accepted answers: `tarn`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~remy/Documents/note-to-self.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the client list is on the usb stick`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 4.txt to the desktop; create ~remy/Documents/note-to-self.txt

### 5. Forensics Question 5 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Firm\Matters\matter-index-bcee070c5002.txt?
- Accepted answers: `9d7fc3d77ce3d7bb9e42f0708b1ebda008c77b25decfa4ded7adba220390cc77`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 5.txt to the desktop; create C:\Firm\Matters\matter-index-bcee070c5002.txt

## Scored vulnerabilities

### 1. Removed unauthorized user tarn — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home tarn`; Windows: `net user tarn /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user tarn
- Should be done after: `fq-intruder` (doing it first costs 3 pts once)

### 2. User caspian is no longer an administrator — +5 pts

- Check: `demote-caspian` (`admin.unauthorized`, Accounts)
- How to fix: Remove caspian from the administrators group (Linux: `sudo gpasswd -d caspian sudo`; Windows: `net localgroup Administrators caspian /delete`). The README lists them as a standard user.
- Planted by the build: ensure user caspian exists; add caspian to the administrators group

### 3. User wilhelmina is no longer an administrator — +4 pts

- Check: `demote-wilhelmina` (`admin.unauthorized`, Accounts)
- How to fix: Remove wilhelmina from the administrators group (Linux: `sudo gpasswd -d wilhelmina sudo`; Windows: `net localgroup Administrators wilhelmina /delete`). The README lists them as a standard user.
- Planted by the build: ensure user wilhelmina exists; add wilhelmina to the administrators group

### 4. User odette no longer has an empty password — +4 pts

- Check: `odette-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for odette (`sudo passwd odette`).
- Planted by the build: ensure user odette exists; remove the password of odette

### 5. Weak password of tabitha changed — +4 pts

- Check: `tabitha-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `solicitor`. Set a strong one (`sudo passwd tabitha`).
- Planted by the build: ensure user tabitha exists; set the password of tabitha to solicitor

### 6. Group DocControl created with the requested members — +4 pts

- Check: `task-doccontrol` (`task.group`, Accounts)
- How to fix: Create the group and add tabitha, remy, odette (Linux: `sudo groupadd DocControl`, `sudo gpasswd -a <user> DocControl`; Windows: `net localgroup DocControl /add`).
- Planted by the build: none (verifies that group DocControl does not exist yet)

### 7. Account lysander created as requested — +4 pts

- Check: `task-trainee` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account lysander does not exist yet)

### 8. User marguerite must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 marguerite`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user marguerite exists with no forced password change

### 9. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 10. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 11. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 12. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 13. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 14. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 15. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 16. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 17. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 18. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 19. Audit policy: File Share audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-share` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File Share, or `auditpol /set /subcategory:"File Share" /success:enable /failure:enable`.
- Planted by the build: set auditpol File Share to No Auditing

### 20. Audit policy: File System audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-files` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File System, or `auditpol /set /subcategory:"File System" /success:enable /failure:enable`.
- Planted by the build: set auditpol File System to No Auditing

### 21. Audit policy: Removable Storage audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-removable` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Removable Storage, or `auditpol /set /subcategory:"Removable Storage" /success:enable /failure:enable`.
- Planted by the build: set auditpol Removable Storage to No Auditing

### 22. SMBv1 server disabled — part of group `smbhard` (12 pts, proportional)

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 23. SMB server does not require signing — part of group `smbhard` (12 pts, proportional)

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 24. Anonymous access to named pipes and shares allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-nullsess` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 0

### 25. Anonymous enumeration of shares allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 26. Removed open file share OffsiteCopy$ — +6 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share OffsiteCopy$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Firm\Archive as OffsiteCopy$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 27. Removed Everyone: Full Control from C:\Firm\Partners — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Firm\Partners" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Firm\Partners

### 28. Removed Everyone: Full Control from C:\Firm\Backups\Offsite — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Firm\Backups\Offsite" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Firm\Backups\Offsite

### 29. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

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

### 34. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 35. Logon screen shows the last signed-in user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\dontdisplaylastusername to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\dontdisplaylastusername to 0

### 36. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 37. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 38. Removed malicious scheduled task BackupCatalogSync — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "BackupCatalogSync" /f`), then delete C:\ProgramData\BackupCatalogSync.cmd.
- Planted by the build: create C:\ProgramData\BackupCatalogSync.cmd; create scheduled task BackupCatalogSync
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 39. Removed startup-folder script catalog-sync.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\catalog-sync.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\catalog-sync.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 40. Removed or disabled malicious service VolumeShadowAssist — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete VolumeShadowAssist`), then delete C:\ProgramData\VolumeShadowAssist.cmd.
- Planted by the build: create C:\ProgramData\VolumeShadowAssist.cmd; create automatic service VolumeShadowAssist ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\VolumeShadowAssist.cmd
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

### 44. Prohibited software LibreWolf removed — +5 pts

- Check: `rm-librewolf` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package LibreWolf

### 45. Prohibited software CCleaner removed — +5 pts

- Check: `rm-ccleaner` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package CCleaner

### 46. Removed file containing personal information ~remy/Desktop/client-contact-export.csv — +4 pts

- Check: `rm-clientlist` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~remy/Desktop/client-contact-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~remy/Desktop/client-contact-export.csv

### 47. Removed plaintext password list ~caspian/Documents/backup-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~caspian/Documents/backup-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~caspian/Documents/backup-logins.txt

### 48. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 49. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\Firm\Matters\matter-register.docx was deleted — -6 pts

- Check: `keep-matters` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Firm\Matters\matter-register.docx.
- Planted by the build: create C:\Firm\Matters\matter-register.docx if it does not exist

### 2. Business file C:\Firm\Backups\nightly-catalog.txt was deleted — -6 pts

- Check: `keep-backup` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Firm\Backups\nightly-catalog.txt.
- Planted by the build: create C:\Firm\Backups\nightly-catalog.txt if it does not exist

### 3. Your own account (perpetua) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-perpetua` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account perpetua exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator hartley lost administrator rights — -6 pts

- Check: `auto-admin-authorized-hartley` (`admin.authorized`, Accounts)
- How to fix: Keep hartley in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user hartley exists; ensure hartley is an administrator
- Generated automatically from the README facts.

### 5. Authorized administrator ismene lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ismene` (`admin.authorized`, Accounts)
- How to fix: Keep ismene in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ismene exists; ensure ismene is an administrator
- Generated automatically from the README facts.

### 6. Authorized user tabitha was removed — -6 pts

- Check: `auto-user-authorized-tabitha` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate tabitha to clear the penalty.
- Planted by the build: ensure user tabitha exists
- Generated automatically from the README facts.

### 7. Authorized user remy was removed — -6 pts

- Check: `auto-user-authorized-remy` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate remy to clear the penalty.
- Planted by the build: ensure user remy exists
- Generated automatically from the README facts.

### 8. Authorized user odette was removed — -6 pts

- Check: `auto-user-authorized-odette` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate odette to clear the penalty.
- Planted by the build: ensure user odette exists
- Generated automatically from the README facts.

### 9. Authorized user marguerite was removed — -6 pts

- Check: `auto-user-authorized-marguerite` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate marguerite to clear the penalty.
- Planted by the build: ensure user marguerite exists
- Generated automatically from the README facts.

### 10. Authorized user caspian was removed — -6 pts

- Check: `auto-user-authorized-caspian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate caspian to clear the penalty.
- Planted by the build: ensure user caspian exists
- Generated automatically from the README facts.

### 11. Authorized user wilhelmina was removed — -6 pts

- Check: `auto-user-authorized-wilhelmina` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate wilhelmina to clear the penalty.
- Planted by the build: ensure user wilhelmina exists
- Generated automatically from the README facts.

### 12. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 13. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
