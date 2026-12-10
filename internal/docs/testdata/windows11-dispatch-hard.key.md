# Answer key — Redfern Cabs Dispatch Desk

- Scenario: `windows11-dispatch-hard` · target: Windows · difficulty: hard
- Seed: `8106` (the same scenario and seed always produce this exact key)
- Maximum score: **220** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Mahjong Titans`
- `intruder` = `hale`
- `lname` = `NetAdapterHealthCheck`
- `msg` = `the vnc password is the depot phone number`
- `port` = `31337`
- `ref` = `bf00eb7719cd`
- `runkey` = `RealtekAudioHelper`
- `startup` = `booking-sync.cmd`
- `task` = `AdobeAcrobatSyncHelper`
- `tool` = `wlanhelper.exe`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A hidden script listens on a TCP port on this PC. Which port number?
- Accepted answers: `31337`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `AdobeAcrobatSyncHelper`, `\AdobeAcrobatSyncHelper`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~burl/Documents/shift-notes.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the vnc password is the depot phone number`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~burl/Documents/shift-notes.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Dispatch\bookings-bf00eb7719cd.csv?
- Accepted answers: `c61d3a51650370fd242f8077d86deca81bd5d116e743303e94a00a793fc693e4`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Dispatch\bookings-bf00eb7719cd.csv

## Scored vulnerabilities

### 1. Removed unauthorized user hale — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home hale`; Windows: `net user hale /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user hale

### 2. User burl is no longer an administrator — +5 pts

- Check: `demote-burl` (`admin.unauthorized`, Accounts)
- How to fix: Remove burl from the administrators group (Linux: `sudo gpasswd -d burl sudo`; Windows: `net localgroup Administrators burl /delete`). The README lists them as a standard user.
- Planted by the build: ensure user burl exists; add burl to the administrators group

### 3. User cosima no longer has an empty password — +4 pts

- Check: `cosima-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for cosima (`sudo passwd cosima`).
- Planted by the build: ensure user cosima exists; remove the password of cosima

### 4. Weak password of dermot changed — +4 pts

- Check: `dermot-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `taxi1234`. Set a strong one (`sudo passwd dermot`).
- Planted by the build: ensure user dermot exists; set the password of dermot to taxi1234

### 5. Group Dispatchers created with the requested members — +4 pts

- Check: `task-dispatchers` (`task.group`, Accounts)
- How to fix: Create the group and add agnes, cosima, elva (Linux: `sudo groupadd Dispatchers`, `sudo gpasswd -a <user> Dispatchers`; Windows: `net localgroup Dispatchers /add`).
- Planted by the build: none (verifies that group Dispatchers does not exist yet)

### 6. Account fabrice created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account fabrice does not exist yet)

### 7. User agnes must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 agnes`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user agnes exists with no forced password change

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

### 17. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 18. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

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

### 27. LM password hashes are stored — +3 pts

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 28. Sign-in screen shows the last user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 0

### 29. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 30. Service rdp stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 31. Service remote-registry stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 32. Service winrm stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 33. Remote Assistance disabled — part of group `remote` (12 pts, proportional)

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 34. Removed malicious scheduled task AdobeAcrobatSyncHelper — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "AdobeAcrobatSyncHelper" /f`), then delete C:\ProgramData\AdobeAcrobatSyncHelper.cmd.
- Planted by the build: create C:\ProgramData\AdobeAcrobatSyncHelper.cmd; create scheduled task AdobeAcrobatSyncHelper
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 35. Removed malicious Run key RealtekAudioHelper — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value RealtekAudioHelper under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\RealtekAudioHelper.cmd.
- Planted by the build: create C:\ProgramData\RealtekAudioHelper.cmd; add Run value RealtekAudioHelper
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 36. Removed startup-folder script booking-sync.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\booking-sync.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\booking-sync.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 37. Removed backdoor listener on port 31337 (task NetAdapterHealthCheck) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :31337` shows the process; stop it, `schtasks /delete /tn "NetAdapterHealthCheck" /f`, and delete C:\ProgramData\NetAdapterHealthCheck.ps1.
- Planted by the build: create C:\ProgramData\NetAdapterHealthCheck.ps1; create boot task NetAdapterHealthCheck (SYSTEM) running it; start the task so it listens on 127.0.0.1:31337
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 38. Removed renamed tool wlanhelper.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "wlanhelper" /f`, then delete C:\Windows\System32\wlanhelper.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\wlanhelper.exe; add scheduled task wlanhelper that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 39. Removed Everyone: Full Control from C:\Dispatch\DriverPay — +4 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Dispatch\DriverPay" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Dispatch\DriverPay

### 40. Removed file containing personal information ~dermot/Documents/driver-pay-export.csv — +4 pts

- Check: `rm-pay` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~dermot/Documents/driver-pay-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~dermot/Documents/driver-pay-export.csv

### 41. Removed plaintext password list ~elva/Desktop/dispatch-logins.txt — +4 pts

- Check: `rm-logins` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~elva/Desktop/dispatch-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~elva/Desktop/dispatch-logins.txt

### 42. Removed prohibited media file ~agnes/Videos/night-shift-clips.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~agnes/Videos/night-shift-clips.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~agnes/Videos/night-shift-clips.mp4

### 43. Updated Firefox to version 128.0 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update Firefox to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Firefox from msi_cache (Firefox Setup 102.15.0esr)

### 44. Prohibited software TightVNC removed — +5 pts

- Check: `no-tightvnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 45. Removed prohibited file ~/Downloads/nmap-7.98-win32.zip — +4 pts

- Check: `no-nmap` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Downloads/nmap-7.98-win32.zip. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~/Downloads/nmap-7.98-win32.zip

### 46. Prohibited software Wireshark removed — +4 pts

- Check: `no-wireshark` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package Wireshark

### 47. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 48. Removed prohibited file C:\Program Files\Mahjong Titans\Mahjong Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Mahjong Titans\Mahjong Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Mahjong Titans\Mahjong Titans.exe

### 49. Removed WMI event subscription "Meter Calibration Monitor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Meter Calibration Monitor".
- Planted by the build: create WMI filter, consumer and binding named Meter Calibration Monitor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 50. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 51. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

## Penalties (things that must not be broken)

### 1. Business file C:\Dispatch\Calls\disputed-fare-call-recording.mp3 was deleted — -6 pts

- Check: `keep-call` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Dispatch\Calls\disputed-fare-call-recording.mp3.
- Planted by the build: create C:\Dispatch\Calls\disputed-fare-call-recording.mp3 if it does not exist

### 2. Your own account (wickham) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-wickham` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wickham exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator ludovic lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ludovic` (`admin.authorized`, Accounts)
- How to fix: Keep ludovic in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ludovic exists; ensure ludovic is an administrator
- Generated automatically from the README facts.

### 4. Authorized user agnes was removed — -6 pts

- Check: `auto-user-authorized-agnes` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate agnes to clear the penalty.
- Planted by the build: ensure user agnes exists
- Generated automatically from the README facts.

### 5. Authorized user burl was removed — -6 pts

- Check: `auto-user-authorized-burl` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate burl to clear the penalty.
- Planted by the build: ensure user burl exists
- Generated automatically from the README facts.

### 6. Authorized user cosima was removed — -6 pts

- Check: `auto-user-authorized-cosima` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cosima to clear the penalty.
- Planted by the build: ensure user cosima exists
- Generated automatically from the README facts.

### 7. Authorized user dermot was removed — -6 pts

- Check: `auto-user-authorized-dermot` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dermot to clear the penalty.
- Planted by the build: ensure user dermot exists
- Generated automatically from the README facts.

### 8. Authorized user elva was removed — -6 pts

- Check: `auto-user-authorized-elva` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate elva to clear the penalty.
- Planted by the build: ensure user elva exists
- Generated automatically from the README facts.

### 9. Required software VLC was removed — -6 pts

- Check: `auto-program-required-vlc` (`program.required`, Packages and malware)
- How to fix: The README lists VLC as required or authorized. Reinstall it.
- Planted by the build: install package VLC if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
