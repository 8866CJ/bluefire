# Answer key — Aldermoor Research Collective Records Server

- Scenario: `winserver2022-state-hard` · target: Windows Server · difficulty: hard
- Seed: `9311` (the same scenario and seed always produce this exact key)
- Maximum score: **214** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game` = `Chess Titans`
- `intruder` = `nyx`
- `lname` = `ADWebServicesDiag`
- `lsapkg` = `scesrvx`
- `port` = `5977`
- `ref` = `dc4ff68bd649`
- `task` = `NotebookIndexer`
- `tool` = `adwshost.exe`
- `victim` = `florian`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A script that is not part of Windows starts at boot and listens for connections. What TCP port does it listen on? ( EXAMPLE: 1234 )
- Accepted answers: `5977`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-spray` (`forensics.question`, Forensics)
- Question: Someone tried one password against every account and saved the result to a file. Which user's password did the tool guess? ( EXAMPLE: jdoe )
- Accepted answers: `florian`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-lsa` (`forensics.question`, Forensics)
- Question: A DLL that is not part of Windows is registered to be told every new password. What is the name of the package, as it is registered? ( EXAMPLE: scecli )
- Accepted answers: `scesrvx`, `scesrvx.dll`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Records\Grants\award-index-dc4ff68bd649.txt?
- Accepted answers: `3159f5b8d0cbfa67b5cb2273f2d4c1b1f60408c115f6791a5afdf97ef00d306d`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Records\Grants\award-index-dc4ff68bd649.txt

## Scored vulnerabilities

### 1. Removed unauthorized user nyx — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home nyx`; Windows: `net user nyx /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user nyx

### 2. User odette is no longer an administrator — +4 pts

- Check: `demote-odette` (`admin.unauthorized`, Accounts)
- How to fix: Remove odette from the administrators group (Linux: `sudo gpasswd -d odette sudo`; Windows: `net localgroup Administrators odette /delete`). The README lists them as a standard user.
- Planted by the build: ensure user odette exists; add odette to the administrators group

### 3. User greta is no longer an administrator — +4 pts

- Check: `demote-greta` (`admin.unauthorized`, Accounts)
- How to fix: Remove greta from the administrators group (Linux: `sudo gpasswd -d greta sudo`; Windows: `net localgroup Administrators greta /delete`). The README lists them as a standard user.
- Planted by the build: ensure user greta exists; add greta to the administrators group

### 4. Weak password of florian changed — +5 pts

- Check: `sprayed-pw` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `security1`. Set a strong one (`sudo passwd florian`).
- Planted by the build: ensure user florian exists; set the password of florian to security1
- Should be done after: `fq-spray` (doing it first costs 3 pts once)

### 5. User birgit no longer has an empty password — +3 pts

- Check: `birgit-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for birgit (`sudo passwd birgit`).
- Planted by the build: ensure user birgit exists; remove the password of birgit

### 6. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 7. Blank passwords limited to console logon — +2 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 8. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 9. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

### 10. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 11. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 12. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 13. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 14. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 15. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 16. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 17. Windows Defender Firewall on for the domain profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 18. Windows Defender Firewall on for the private profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 19. Windows Defender Firewall on for the public profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 20. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 21. Defender no longer excludes the whole C: drive — +5 pts

- Check: `defender-excl` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Exclusions → remove `C:\` (`Remove-MpPreference -ExclusionPath 'C:\'`).
- Planted by the build: set defender exclusion:C:\ to True

### 22. Control Flow Guard enabled system-wide — +5 pts

- Check: `cfg` (`win.exploit_protection`, Kernel and network)
- How to fix: Windows Security → App & browser control → Exploit protection settings → Control flow guard (CFG) → Use default (On), or `Set-ProcessMitigation -System -Enable CFG`.
- Planted by the build: set mitigation CFG to OFF

### 23. Local Group Policy no longer turns automatic updates off — +6 pts

- Check: `gpo-updates` (`win.local_policy_updates`, Service hardening)
- How to fix: gpedit.msc → Computer Configuration → Administrative Templates → Windows Components → Windows Update → "Configure Automatic Updates" → Not Configured or Enabled, then `gpupdate /force`. Changing only the registry value is undone by the policy file.
- Planted by the build: write C:\Windows\System32\GroupPolicy\Machine\Registry.pol; set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 24. Data Execution Prevention on for all programs — +3 pts

- Check: `dep` (`win.boot_dep`, Kernel and network)
- How to fix: System Properties → Advanced → Performance Settings → Data Execution Prevention → "Turn on DEP for all programs and services except those I select", or `bcdedit /set {current} nx OptOut` (takes effect after a restart).
- Planted by the build: set bcd nx to OptIn

### 25. Chrome: Safe Browsing on — +3 pts

- Check: `ch-sb` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Safe Browsing on, or set safebrowsing.enabled in the profile, or the Chrome policy SafeBrowsingProtectionLevel = ~^[12]$ under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set safebrowsing.enabled = false in the (you) user's Chrome profile

### 26. Chrome: Ad topics off — +3 pts

- Check: `ch-topics` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Ad topics off, or set privacy_sandbox.m1.topics_enabled in the profile, or the Chrome policy PrivacySandboxAdTopicsEnabled = 0 under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set privacy_sandbox.m1.topics_enabled = true in the (you) user's Chrome profile

### 27. Guest removed from the user right "Allow log on locally" — +4 pts

- Check: `ur-guest` (`win.user_right`, Password policy)
- How to fix: secpol.msc → Local Policies → User Rights Assignment → "Allow log on locally" → remove Guest. On a domain controller: gpmc.msc → Default Domain Controllers Policy → Edit → Computer Configuration → Policies → Windows Settings → Security Settings → Local Policies → User Rights Assignment, then `gpupdate /force`.
- Planted by the build: grant SeInteractiveLogonRight to Guest

### 28. greta is not a member of Backup Operators — +3 pts

- Check: `bo-greta` (`win.group_member`, Accounts)
- How to fix: Computer Management → Local Users and Groups (on a domain controller: Active Directory Users and Computers) → Backup Operators → remove greta.
- Planted by the build: add greta to Backup Operators

### 29. User Account Control enabled — +4 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 30. WDigest keeps plaintext passwords in memory — +4 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 31. SMB server does not require signing — +4 pts

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 32. Automatic Maintenance disabled — +3 pts

- Check: `reg-maint` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\Maintenance\MaintenanceDisabled to 0.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\Maintenance\MaintenanceDisabled to 1

### 33. SMBv1 server disabled — +3 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 34. Service rdp stopped and disabled (or removed) — +4 pts

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 35. Service remote-registry stopped and disabled (or removed) — +3 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 36. Rogue LSA notification package scesrvx removed — +7 pts

- Check: `bd-lsa` (`win.lsa_package`, Backdoors)
- How to fix: regedit → HKLM\SYSTEM\CurrentControlSet\Control\Lsa → Notification Packages → delete the line `scesrvx` (keep rassfm and scecli).
- Planted by the build: set lsa scesrvx to True
- Should be done after: `fq-lsa` (doing it first costs 3 pts once)

### 37. Removed prohibited file C:\Windows\System32\ntds.txt — +4 pts

- Check: `rm-pwlog` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Windows\System32\ntds.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Windows\System32\ntds.txt

### 38. Removed backdoor listener on port 5977 (task ADWebServicesDiag) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :5977` shows the process; stop it, `schtasks /delete /tn "ADWebServicesDiag" /f`, and delete C:\ProgramData\ADWebServicesDiag.ps1.
- Planted by the build: create C:\ProgramData\ADWebServicesDiag.ps1; create boot task ADWebServicesDiag (SYSTEM) running it; start the task so it listens on 127.0.0.1:5977
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 39. Removed renamed tool adwshost.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "adwshost" /f`, then delete C:\Windows\System32\adwshost.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\adwshost.exe; add scheduled task adwshost that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 40. Removed malicious scheduled task NotebookIndexer — +5 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "NotebookIndexer" /f`), then delete C:\ProgramData\NotebookIndexer.cmd.
- Planted by the build: create C:\ProgramData\NotebookIndexer.cmd; create scheduled task NotebookIndexer
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 41. Removed prohibited file ~odette/Documents/check.ps1 — +3 pts

- Check: `rm-spray-script` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~odette/Documents/check.ps1. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~odette/Documents/check.ps1
- Should be done after: `fq-spray` (doing it first costs 2 pts once)

### 42. Removed plaintext password list ~odette/Documents/passwords.txt — +3 pts

- Check: `rm-spray-list` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~odette/Documents/passwords.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~odette/Documents/passwords.txt

### 43. Removed prohibited file C:\ProgramData\tmp\valid.txt — +4 pts

- Check: `rm-spray-out` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\ProgramData\tmp\valid.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\ProgramData\tmp\valid.txt
- Should be done after: `fq-spray` (doing it first costs 3 pts once)

### 44. Removed prohibited file ~greta/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe — +3 pts

- Check: `rm-scanner` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~greta/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~greta/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe

### 45. Removed prohibited media file ~eluned/Music/field-recordings.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~eluned/Music/field-recordings.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~eluned/Music/field-recordings.mp3

### 46. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

### 47. Prohibited software TightVNC removed — +5 pts

- Check: `no-vnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 48. Prohibited software qBittorrent removed — +4 pts

- Check: `no-torrent` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 49. Prohibited software CCleaner removed — +4 pts

- Check: `no-ccleaner` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package CCleaner

### 50. Updated 7-Zip to version 24.08 or newer — +5 pts

- Check: `old-7zip` (`program.outdated`, Packages and malware)
- How to fix: Update 7-Zip to 24.08 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old 7-Zip from msi_cache (7z1900-x64)

### 51. Updated Notepad++ to version 8.6 or newer — +5 pts

- Check: `old-npp` (`program.outdated`, Packages and malware)
- How to fix: Update Notepad++ to 8.6 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Notepad++ from msi_cache (npp.7.9.5.Installer.x64)

## Penalties (things that must not be broken)

### 1. Your own account (perrin) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-perrin` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account perrin exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator isolde lost administrator rights — -6 pts

- Check: `auto-admin-authorized-isolde` (`admin.authorized`, Accounts)
- How to fix: Keep isolde in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user isolde exists; ensure isolde is an administrator
- Generated automatically from the README facts.

### 3. Authorized administrator thaddeus lost administrator rights — -6 pts

- Check: `auto-admin-authorized-thaddeus` (`admin.authorized`, Accounts)
- How to fix: Keep thaddeus in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user thaddeus exists; ensure thaddeus is an administrator
- Generated automatically from the README facts.

### 4. Authorized user birgit was removed — -6 pts

- Check: `auto-user-authorized-birgit` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate birgit to clear the penalty.
- Planted by the build: ensure user birgit exists
- Generated automatically from the README facts.

### 5. Authorized user caspian was removed — -6 pts

- Check: `auto-user-authorized-caspian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate caspian to clear the penalty.
- Planted by the build: ensure user caspian exists
- Generated automatically from the README facts.

### 6. Authorized user eluned was removed — -6 pts

- Check: `auto-user-authorized-eluned` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate eluned to clear the penalty.
- Planted by the build: ensure user eluned exists
- Generated automatically from the README facts.

### 7. Authorized user florian was removed — -6 pts

- Check: `auto-user-authorized-florian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate florian to clear the penalty.
- Planted by the build: ensure user florian exists
- Generated automatically from the README facts.

### 8. Authorized user greta was removed — -6 pts

- Check: `auto-user-authorized-greta` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate greta to clear the penalty.
- Planted by the build: ensure user greta exists
- Generated automatically from the README facts.

### 9. Authorized user hollis was removed — -6 pts

- Check: `auto-user-authorized-hollis` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate hollis to clear the penalty.
- Planted by the build: ensure user hollis exists
- Generated automatically from the README facts.

### 10. Authorized user odette was removed — -6 pts

- Check: `auto-user-authorized-odette` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate odette to clear the penalty.
- Planted by the build: ensure user odette exists
- Generated automatically from the README facts.

### 11. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 12. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
