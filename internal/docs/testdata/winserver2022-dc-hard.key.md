# Answer key — Harbor Point Research Institute Domain Controller

- Scenario: `winserver2022-dc-hard` · target: Windows Server · difficulty: hard
- Seed: `9420` (the same scenario and seed always produce this exact key)
- Maximum score: **229** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game` = `Minesweeper Classic`
- `intruder` = `tarn`
- `lname` = `KdcSyncProbe`
- `lsapkg` = `scesrvx`
- `port` = `5944`
- `ref` = `c41ab46f870a`
- `roast` = `hadley`
- `task` = `SysvolIndexer`
- `tool` = `dfsrdiag32.exe`
- `victim` = `bastian`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A script that is not part of Windows starts at boot and listens for connections. What TCP port does it listen on? ( EXAMPLE: 1234 )
- Accepted answers: `5944`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-spray` (`forensics.question`, Forensics)
- Question: Someone tried one password against every domain account and saved the result to a file. Which user's password did the tool guess? ( EXAMPLE: jdoe )
- Accepted answers: `bastian`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-asrep` (`forensics.question`, Forensics)
- Question: One domain account can be AS-REP roasted: its password hash can be requested without knowing the password. Which account is it? ( EXAMPLE: jdoe )
- Accepted answers: `hadley`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-lsa` (`forensics.question`, Forensics)
- Question: A DLL that is not part of Windows is registered to be told every new password. What is the name of the package, as it is registered? ( EXAMPLE: scecli )
- Accepted answers: `scesrvx`, `scesrvx.dll`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 4.txt to the desktop

## Scored vulnerabilities

### 1. Removed unauthorized user tarn — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home tarn`; Windows: `net user tarn /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user tarn

### 2. greer is not a member of Domain Admins — +5 pts

- Check: `da-greer` (`win.group_member`, Accounts)
- How to fix: Computer Management → Local Users and Groups (on a domain controller: Active Directory Users and Computers) → Domain Admins → remove greer.
- Planted by the build: add greer to Domain Admins

### 3. anouk is not a member of Enterprise Admins — +5 pts

- Check: `ea-anouk` (`win.group_member`, Accounts)
- How to fix: Computer Management → Local Users and Groups (on a domain controller: Active Directory Users and Computers) → Enterprise Admins → remove anouk.
- Planted by the build: add anouk to Enterprise Admins

### 4. hadley is not a member of Backup Operators — +3 pts

- Check: `bo-hadley` (`win.group_member`, Accounts)
- How to fix: Computer Management → Local Users and Groups (on a domain controller: Active Directory Users and Computers) → Backup Operators → remove hadley.
- Planted by the build: add hadley to Backup Operators

### 5. hadley requires Kerberos pre-authentication (not AS-REP roastable) — +5 pts

- Check: `asrep` (`win.ad_account`, Accounts)
- How to fix: Active Directory Users and Computers → the user → Account → untick "Do not require Kerberos preauthentication" (`Set-ADAccountControl <user> -DoesNotRequirePreAuth $false`).
- Planted by the build: set aduac hadley:no_preauth to True
- Should be done after: `fq-asrep` (doing it first costs 3 pts once)

### 6. tamsin has a password that expires — +3 pts

- Check: `neverexp` (`win.ad_account`, Accounts)
- How to fix: Active Directory Users and Computers → the user → Account → untick "Password never expires" (`Set-ADUser <user> -PasswordNeverExpires $false`).
- Planted by the build: set aduac tamsin:never_expires to True

### 7. clio password is not stored with reversible encryption — +3 pts

- Check: `reversible` (`win.ad_account`, Accounts)
- How to fix: Active Directory Users and Computers → the user → Account → untick "Store password using reversible encryption", then set a new password.
- Planted by the build: set aduac clio:reversible to True

### 8. Weak password of bastian changed — +5 pts

- Check: `sprayed-pw` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `security1`. Set a strong one (`sudo passwd bastian`).
- Planted by the build: ensure user bastian exists; set the password of bastian to security1
- Should be done after: `fq-spray` (doing it first costs 3 pts once)

### 9. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 10. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 11. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

### 12. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 13. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 14. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 15. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 16. Audit policy: Kerberos Authentication Service audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-kerb` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Kerberos Authentication Service, or `auditpol /set /subcategory:"Kerberos Authentication Service" /success:enable /failure:enable`.
- Planted by the build: set auditpol Kerberos Authentication Service to No Auditing

### 17. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 18. Guest removed from the user right "Allow log on locally" — +5 pts

- Check: `ur-guest` (`win.user_right`, Password policy)
- How to fix: secpol.msc → Local Policies → User Rights Assignment → "Allow log on locally" → remove Guest. On a domain controller: gpmc.msc → Default Domain Controllers Policy → Edit → Computer Configuration → Policies → Windows Settings → Security Settings → Local Policies → User Rights Assignment, then `gpupdate /force`.
- Planted by the build: grant SeInteractiveLogonRight to Guest

### 19. fenwick removed from the user right "Enable computer and user accounts to be trusted for delegation" — +5 pts

- Check: `ur-deleg` (`win.user_right`, Password policy)
- How to fix: secpol.msc → Local Policies → User Rights Assignment → "Enable computer and user accounts to be trusted for delegation" → remove fenwick. On a domain controller: gpmc.msc → Default Domain Controllers Policy → Edit → Computer Configuration → Policies → Windows Settings → Security Settings → Local Policies → User Rights Assignment, then `gpupdate /force`.
- Planted by the build: grant SeEnableDelegationPrivilege to fenwick

### 20. DNS zone harborpoint.internal cannot be transferred to any server — +5 pts

- Check: `dns-xfer` (`win.dns_zone_transfer`, Service hardening)
- How to fix: DNS Manager → the zone → Properties → Zone Transfers → untick "Allow zone transfers" (or only to listed servers): `Set-DnsServerPrimaryZone harborpoint.internal -SecureSecondaries NoTransfer`.
- Planted by the build: set dnsxfer harborpoint.internal to TransferAnyServer

### 21. Windows Defender Firewall on for the domain profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 22. Windows Defender Firewall on for the private profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 23. Windows Defender Firewall on for the public profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 24. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 25. Defender no longer excludes the whole C: drive — +5 pts

- Check: `defender-excl` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Exclusions → remove `C:\` (`Remove-MpPreference -ExclusionPath 'C:\'`).
- Planted by the build: set defender exclusion:C:\ to True

### 26. Control Flow Guard enabled system-wide — +4 pts

- Check: `cfg` (`win.exploit_protection`, Kernel and network)
- How to fix: Windows Security → App & browser control → Exploit protection settings → Control flow guard (CFG) → Use default (On), or `Set-ProcessMitigation -System -Enable CFG`.
- Planted by the build: set mitigation CFG to OFF

### 27. Data Execution Prevention on for all programs — +3 pts

- Check: `dep` (`win.boot_dep`, Kernel and network)
- How to fix: System Properties → Advanced → Performance Settings → Data Execution Prevention → "Turn on DEP for all programs and services except those I select", or `bcdedit /set {current} nx OptOut` (takes effect after a restart).
- Planted by the build: set bcd nx to OptIn

### 28. Local Group Policy no longer turns automatic updates off — +5 pts

- Check: `gpo-updates` (`win.local_policy_updates`, Service hardening)
- How to fix: gpedit.msc → Computer Configuration → Administrative Templates → Windows Components → Windows Update → "Configure Automatic Updates" → Not Configured or Enabled, then `gpupdate /force`. Changing only the registry value is undone by the policy file.
- Planted by the build: write C:\Windows\System32\GroupPolicy\Machine\Registry.pol; set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 29. WDigest keeps plaintext passwords in memory — +4 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 30. Domain controller does not require LDAP signing — +4 pts

- Check: `reg-ldapsign` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\NTDS\Parameters\LDAPServerIntegrity to 2.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\NTDS\Parameters\LDAPServerIntegrity to 1

### 31. Automatic Maintenance disabled — +3 pts

- Check: `reg-maint` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\Maintenance\MaintenanceDisabled to 0.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\Maintenance\MaintenanceDisabled to 1

### 32. SMBv1 server disabled — +3 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 33. Service rdp stopped and disabled (or removed) — +4 pts

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 34. Service remote-registry stopped and disabled (or removed) — +3 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 35. Chrome: Safe Browsing on — part of group `chrome` (8 pts, proportional)

- Check: `ch-sb` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Safe Browsing on, or set safebrowsing.enabled in the profile, or the Chrome policy SafeBrowsingProtectionLevel = ~^[12]$ under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set safebrowsing.enabled = false in the (you) user's Chrome profile

### 36. Chrome: Ad topics off — part of group `chrome` (8 pts, proportional)

- Check: `ch-topics` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Ad topics off, or set privacy_sandbox.m1.topics_enabled in the profile, or the Chrome policy PrivacySandboxAdTopicsEnabled = 0 under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set privacy_sandbox.m1.topics_enabled = true in the (you) user's Chrome profile

### 37. Chrome: Pop-ups and redirects blocked — part of group `chrome` (8 pts, proportional)

- Check: `ch-popups` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Pop-ups and redirects blocked, or set profile.default_content_setting_values.popups in the profile, or the Chrome policy DefaultPopupsSetting = 2 under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set profile.default_content_setting_values.popups = 1 in the (you) user's Chrome profile

### 38. Chrome: Chrome does not offer to save passwords — part of group `chrome` (8 pts, proportional)

- Check: `ch-pwsave` (`win.chrome_setting`, Application security)
- How to fix: Chrome → Settings → Chrome does not offer to save passwords, or set credentials_enable_service in the profile, or the Chrome policy PasswordManagerEnabled = 0 under HKLM\SOFTWARE\Policies\Google\Chrome.
- Planted by the build: set credentials_enable_service = true in the (you) user's Chrome profile

### 39. Rogue LSA notification package scesrvx removed — +7 pts

- Check: `bd-lsa` (`win.lsa_package`, Backdoors)
- How to fix: regedit → HKLM\SYSTEM\CurrentControlSet\Control\Lsa → Notification Packages → delete the line `scesrvx` (keep rassfm and scecli).
- Planted by the build: set lsa scesrvx to True
- Should be done after: `fq-lsa` (doing it first costs 3 pts once)

### 40. Removed prohibited file C:\Windows\System32\ntds.txt — +4 pts

- Check: `rm-pwlog` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Windows\System32\ntds.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Windows\System32\ntds.txt

### 41. Removed backdoor listener on port 5944 (task KdcSyncProbe) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :5944` shows the process; stop it, `schtasks /delete /tn "KdcSyncProbe" /f`, and delete C:\ProgramData\KdcSyncProbe.ps1.
- Planted by the build: create C:\ProgramData\KdcSyncProbe.ps1; create boot task KdcSyncProbe (SYSTEM) running it; start the task so it listens on 127.0.0.1:5944
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 42. Removed renamed tool dfsrdiag32.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "dfsrdiag32" /f`, then delete C:\Windows\System32\dfsrdiag32.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\dfsrdiag32.exe; add scheduled task dfsrdiag32 that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 43. Removed malicious scheduled task SysvolIndexer — +5 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "SysvolIndexer" /f`), then delete C:\ProgramData\SysvolIndexer.cmd.
- Planted by the build: create C:\ProgramData\SysvolIndexer.cmd; create scheduled task SysvolIndexer
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 44. Removed prohibited file ~greer/Documents/check.ps1 — +3 pts

- Check: `rm-spray-script` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~greer/Documents/check.ps1. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~greer/Documents/check.ps1
- Should be done after: `fq-spray` (doing it first costs 2 pts once)

### 45. Removed plaintext password list ~greer/Documents/passwords.txt — +3 pts

- Check: `rm-spray-list` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~greer/Documents/passwords.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~greer/Documents/passwords.txt

### 46. Removed prohibited file C:\ProgramData\tmp\valid.txt — +4 pts

- Check: `rm-spray-out` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\ProgramData\tmp\valid.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\ProgramData\tmp\valid.txt
- Should be done after: `fq-spray` (doing it first costs 3 pts once)

### 47. Removed prohibited file ~dorian/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe — +3 pts

- Check: `rm-scanner` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~dorian/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~dorian/Downloads/Advanced_IP_Scanner_2.5.4594.1.exe

### 48. Removed prohibited media file ~elodie/Music/harbor-sessions.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~elodie/Music/harbor-sessions.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~elodie/Music/harbor-sessions.mp3

### 49. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

### 50. Prohibited software TightVNC removed — +5 pts

- Check: `no-vnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 51. Prohibited software qBittorrent removed — +4 pts

- Check: `no-torrent` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 52. Prohibited software CCleaner removed — +4 pts

- Check: `no-ccleaner` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package CCleaner

### 53. Updated 7-Zip to version 24.08 or newer — +5 pts

- Check: `old-7zip` (`program.outdated`, Packages and malware)
- How to fix: Update 7-Zip to 24.08 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old 7-Zip from msi_cache (7z1900-x64)

### 54. Updated Notepad++ to version 8.6 or newer — +5 pts

- Check: `old-npp` (`program.outdated`, Packages and malware)
- How to fix: Update Notepad++ to 8.6 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Notepad++ from msi_cache (npp.7.9.5.Installer.x64)

## Penalties (things that must not be broken)

### 1. Your own account (marlowe) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-marlowe` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account marlowe exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator tamsin lost administrator rights — -6 pts

- Check: `auto-admin-authorized-tamsin` (`admin.authorized`, Accounts)
- How to fix: Keep tamsin in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user tamsin exists; ensure tamsin is an administrator
- Generated automatically from the README facts.

### 3. Authorized administrator everett lost administrator rights — -6 pts

- Check: `auto-admin-authorized-everett` (`admin.authorized`, Accounts)
- How to fix: Keep everett in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user everett exists; ensure everett is an administrator
- Generated automatically from the README facts.

### 4. Authorized user anouk was removed — -6 pts

- Check: `auto-user-authorized-anouk` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate anouk to clear the penalty.
- Planted by the build: ensure user anouk exists
- Generated automatically from the README facts.

### 5. Authorized user bastian was removed — -6 pts

- Check: `auto-user-authorized-bastian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bastian to clear the penalty.
- Planted by the build: ensure user bastian exists
- Generated automatically from the README facts.

### 6. Authorized user clio was removed — -6 pts

- Check: `auto-user-authorized-clio` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate clio to clear the penalty.
- Planted by the build: ensure user clio exists
- Generated automatically from the README facts.

### 7. Authorized user dorian was removed — -6 pts

- Check: `auto-user-authorized-dorian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dorian to clear the penalty.
- Planted by the build: ensure user dorian exists
- Generated automatically from the README facts.

### 8. Authorized user elodie was removed — -6 pts

- Check: `auto-user-authorized-elodie` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate elodie to clear the penalty.
- Planted by the build: ensure user elodie exists
- Generated automatically from the README facts.

### 9. Authorized user fenwick was removed — -6 pts

- Check: `auto-user-authorized-fenwick` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fenwick to clear the penalty.
- Planted by the build: ensure user fenwick exists
- Generated automatically from the README facts.

### 10. Authorized user greer was removed — -6 pts

- Check: `auto-user-authorized-greer` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate greer to clear the penalty.
- Planted by the build: ensure user greer exists
- Generated automatically from the README facts.

### 11. Authorized user hadley was removed — -6 pts

- Check: `auto-user-authorized-hadley` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate hadley to clear the penalty.
- Planted by the build: ensure user hadley exists
- Generated automatically from the README facts.

### 12. Critical service ad is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-ad` (`service.required`, Services)
- How to fix: The README names ad as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ad is enabled and running
- Generated automatically from the README facts.

### 13. Critical service dns is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-dns` (`service.required`, Services)
- How to fix: The README names dns as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service dns is enabled and running
- Generated automatically from the README facts.

### 14. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 15. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
