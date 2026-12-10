# Answer key — Marrowfield Community Radio Web Server

- Scenario: `winserver2022-media-hard` · target: Windows Server · difficulty: hard
- Seed: `8204` (the same scenario and seed always produce this exact key)
- Maximum score: **219** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Minesweeper Classic`
- `game3` = `Bubble Pop`
- `intruder` = `nyx`
- `lname` = `DiagnosticsPolicyRefresh`
- `port` = `5555`
- `ref` = `30f4b6fe3b19`
- `runkey` = `StreamEncoderTray`
- `tool` = `dwmhostsvc.exe`
- `wmi` = `Audio Level Sampler`

## Forensics questions

### 1. Forensics Question 1 correct — +8 pts

- Check: `fq-wmi` (`forensics.question`, Forensics)
- Question: A permanent WMI event subscription runs a command on a timer. What is the name of its event filter?
- Accepted answers: `Audio Level Sampler`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A hidden scheduled task keeps a listener open on a TCP port. Which port number?
- Accepted answers: `5555`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~quillon/Documents/stream-notes.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `pass the stream key to the new guy`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~quillon/Documents/stream-notes.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\inetpub\wwwroot\schedule\week-30f4b6fe3b19.txt?
- Accepted answers: `0c776ee956dadcf69dfcdb0c21af1809c2aa6728bca15e1fd3f8024aaf989ceb`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\inetpub\wwwroot\schedule\week-30f4b6fe3b19.txt

## Scored vulnerabilities

### 1. Removed unauthorized user nyx — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home nyx`; Windows: `net user nyx /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user nyx

### 2. User quillon is no longer an administrator — +5 pts

- Check: `demote-quillon` (`admin.unauthorized`, Accounts)
- How to fix: Remove quillon from the administrators group (Linux: `sudo gpasswd -d quillon sudo`; Windows: `net localgroup Administrators quillon /delete`). The README lists them as a standard user.
- Planted by the build: ensure user quillon exists; add quillon to the administrators group

### 3. User jessamy is no longer an administrator — +4 pts

- Check: `demote-jessamy` (`admin.unauthorized`, Accounts)
- How to fix: Remove jessamy from the administrators group (Linux: `sudo gpasswd -d jessamy sudo`; Windows: `net localgroup Administrators jessamy /delete`). The README lists them as a standard user.
- Planted by the build: ensure user jessamy exists; add jessamy to the administrators group

### 4. User corvin no longer has an empty password — +4 pts

- Check: `corvin-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for corvin (`sudo passwd corvin`).
- Planted by the build: ensure user corvin exists; remove the password of corvin

### 5. Weak password of mabyn changed — +4 pts

- Check: `mabyn-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Password123`. Set a strong one (`sudo passwd mabyn`).
- Planted by the build: ensure user mabyn exists; set the password of mabyn to Password123

### 6. Group Presenters created with the requested members — +4 pts

- Check: `task-presenters` (`task.group`, Accounts)
- How to fix: Create the group and add isolde, corvin, mabyn (Linux: `sudo groupadd Presenters`, `sudo gpasswd -a <user> Presenters`; Windows: `net localgroup Presenters /add`).
- Planted by the build: none (verifies that group Presenters does not exist yet)

### 7. Account fenwick created as requested — +4 pts

- Check: `task-volunteer` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account fenwick does not exist yet)

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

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

### 17. Audit policy: Account Lockout audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-lockout` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Account Lockout, or `auditpol /set /subcategory:"Account Lockout" /success:enable /failure:enable`.
- Planted by the build: set auditpol Account Lockout to No Auditing

### 18. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 19. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 20. IIS directory browsing disabled — +6 pts

- Check: `iis-browse` (`win.iis`, Service hardening)
- How to fix: IIS Manager → site → Directory Browsing → Disable.
- Planted by the build: set iis directoryBrowse to true

### 21. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 22. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 23. Removed Everyone: Full Control from C:\inetpub\wwwroot\admin — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\inetpub\wwwroot\admin" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\inetpub\wwwroot\admin

### 24. Removed Everyone: Full Control from C:\inetpub\wwwroot\uploads — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\inetpub\wwwroot\uploads" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\inetpub\wwwroot\uploads

### 25. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 26. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 27. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 28. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 29. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 30. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 31. WDigest keeps plaintext passwords in memory — part of group `lsa` (12 pts, proportional)

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 32. LM password hashes are stored — part of group `lsa` (12 pts, proportional)

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 33. LAN Manager authentication level allows LM/NTLMv1 — part of group `lsa` (12 pts, proportional)

- Check: `reg-ntlm` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 1

### 34. Anonymous enumeration of SAM accounts allowed — part of group `lsa` (12 pts, proportional)

- Check: `reg-anonsam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 0

### 35. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 36. Removed malicious Run key StreamEncoderTray — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value StreamEncoderTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\StreamEncoderTray.cmd.
- Planted by the build: create C:\ProgramData\StreamEncoderTray.cmd; add Run value StreamEncoderTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 37. Removed renamed tool dwmhostsvc.exe from System32 and its launcher — +5 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "dwmhostsvc" /f`, then delete C:\Windows\System32\dwmhostsvc.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\dwmhostsvc.exe; add scheduled task dwmhostsvc that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 38. Removed WMI event subscription "Audio Level Sampler" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Audio Level Sampler".
- Planted by the build: create WMI filter, consumer and binding named Audio Level Sampler
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.
- Should be done after: `fq-wmi` (doing it first costs 3 pts once)

### 39. Removed backdoor listener on port 5555 (task DiagnosticsPolicyRefresh) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :5555` shows the process; stop it, `schtasks /delete /tn "DiagnosticsPolicyRefresh" /f`, and delete C:\ProgramData\DiagnosticsPolicyRefresh.ps1.
- Planted by the build: create C:\ProgramData\DiagnosticsPolicyRefresh.ps1; create boot task DiagnosticsPolicyRefresh (SYSTEM) running it; start the task so it listens on 127.0.0.1:5555
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 40. Service spooler stopped and disabled (or removed) — +4 pts

- Check: `no-spooler` (`service.prohibited`, Services)
- How to fix: The README does not list spooler as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service spooler is enabled and running

### 41. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 42. Prohibited software qBittorrent removed — +5 pts

- Check: `rm-qbit` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 43. Removed prohibited media file ~corvin/Music/road-trip-mix.mp3 — +3 pts

- Check: `rm-music` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~corvin/Music/road-trip-mix.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~corvin/Music/road-trip-mix.mp3

### 44. Removed prohibited media file ~mabyn/Videos/concert-bootleg.mp4 — +3 pts

- Check: `rm-video` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~mabyn/Videos/concert-bootleg.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~mabyn/Videos/concert-bootleg.mp4

### 45. Removed prohibited media file C:\Users\Public\Music\party-playlist.mp3 — +3 pts

- Check: `rm-pubmedia` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Users\Public\Music\party-playlist.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at C:\Users\Public\Music\party-playlist.mp3

### 46. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 47. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

### 48. Removed prohibited file ~isolde/Downloads/Bubble Pop/Bubble Pop.exe — +3 pts

- Check: `rm-game3` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~isolde/Downloads/Bubble Pop/Bubble Pop.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~isolde/Downloads/Bubble Pop/Bubble Pop.exe

### 49. Removed prohibited file C:\Users\Public\Games\Racing Legends\racing.exe — +3 pts

- Check: `rm-game4` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Users\Public\Games\Racing Legends\racing.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Users\Public\Games\Racing Legends\racing.exe

### 50. Removed plaintext password list ~quillon/Desktop/stream-logins.txt — +4 pts

- Check: `rm-logins` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~quillon/Desktop/stream-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~quillon/Desktop/stream-logins.txt

### 51. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 52. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\inetpub\wwwroot\media\station-jingle.mp3 was deleted — -6 pts

- Check: `keep-jingle` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\inetpub\wwwroot\media\station-jingle.mp3.
- Planted by the build: create C:\inetpub\wwwroot\media\station-jingle.mp3 if it does not exist

### 2. Business file C:\inetpub\wwwroot\archive\morning-show-latest.mp4 was deleted — -6 pts

- Check: `keep-show` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\inetpub\wwwroot\archive\morning-show-latest.mp4.
- Planted by the build: create C:\inetpub\wwwroot\archive\morning-show-latest.mp4 if it does not exist

### 3. Your own account (linnet) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-linnet` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account linnet exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator ambrose lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ambrose` (`admin.authorized`, Accounts)
- How to fix: Keep ambrose in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ambrose exists; ensure ambrose is an administrator
- Generated automatically from the README facts.

### 5. Authorized administrator tamsin lost administrator rights — -6 pts

- Check: `auto-admin-authorized-tamsin` (`admin.authorized`, Accounts)
- How to fix: Keep tamsin in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user tamsin exists; ensure tamsin is an administrator
- Generated automatically from the README facts.

### 6. Authorized user isolde was removed — -6 pts

- Check: `auto-user-authorized-isolde` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate isolde to clear the penalty.
- Planted by the build: ensure user isolde exists
- Generated automatically from the README facts.

### 7. Authorized user corvin was removed — -6 pts

- Check: `auto-user-authorized-corvin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate corvin to clear the penalty.
- Planted by the build: ensure user corvin exists
- Generated automatically from the README facts.

### 8. Authorized user mabyn was removed — -6 pts

- Check: `auto-user-authorized-mabyn` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate mabyn to clear the penalty.
- Planted by the build: ensure user mabyn exists
- Generated automatically from the README facts.

### 9. Authorized user quillon was removed — -6 pts

- Check: `auto-user-authorized-quillon` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate quillon to clear the penalty.
- Planted by the build: ensure user quillon exists
- Generated automatically from the README facts.

### 10. Authorized user jessamy was removed — -6 pts

- Check: `auto-user-authorized-jessamy` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate jessamy to clear the penalty.
- Planted by the build: ensure user jessamy exists
- Generated automatically from the README facts.

### 11. Critical service iis is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-iis` (`service.required`, Services)
- How to fix: The README names iis as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service iis is enabled and running
- Generated automatically from the README facts.

### 12. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 13. Required software VLC was removed — -6 pts

- Check: `auto-program-required-vlc` (`program.required`, Packages and malware)
- How to fix: The README lists VLC as required or authorized. Reinstall it.
- Planted by the build: install package VLC if missing
- Generated automatically from the README facts.

### 14. Required software Google Chrome was removed — -6 pts

- Check: `auto-program-required-google-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Google Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Google Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
