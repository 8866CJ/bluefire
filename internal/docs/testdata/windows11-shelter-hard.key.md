# Answer key — Brightwater Animal Shelter Intake Desk

- Scenario: `windows11-shelter-hard` · target: Windows · difficulty: hard
- Seed: `8102` (the same scenario and seed always produce this exact key)
- Maximum score: **206** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Chess Titans`
- `ifeo` = `Magnify.exe`
- `intruder` = `vex`
- `msg` = `password is still on the sticky note`
- `ref` = `ed905c8c0d5d`
- `startup` = `label-helper.cmd`
- `tool` = `wlanhelper.exe`
- `wmi` = `Thermal Zone Monitor`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-startup` (`forensics.question`, Forensics)
- Question: A script in the all-users Startup folder runs every time anyone logs on. What is the script's file name?
- Accepted answers: `label-helper.cmd`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +8 pts

- Check: `fq-wmi` (`forensics.question`, Forensics)
- Question: A permanent WMI event subscription runs a command on a timer. What is the name of its event filter?
- Accepted answers: `Thermal Zone Monitor`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~quill/Documents/todo.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `password is still on the sticky note`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~quill/Documents/todo.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Intake\kennel-log-ed905c8c0d5d.txt?
- Accepted answers: `fc15df2f5433292f58d4193e3b1b935753427659e5680fa6f008948036cd3817`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Intake\kennel-log-ed905c8c0d5d.txt

## Scored vulnerabilities

### 1. Removed unauthorized user vex — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home vex`; Windows: `net user vex /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user vex

### 2. User quill is no longer an administrator — +5 pts

- Check: `demote-quill` (`admin.unauthorized`, Accounts)
- How to fix: Remove quill from the administrators group (Linux: `sudo gpasswd -d quill sudo`; Windows: `net localgroup Administrators quill /delete`). The README lists them as a standard user.
- Planted by the build: ensure user quill exists; add quill to the administrators group

### 3. User rafferty no longer has an empty password — +4 pts

- Check: `rafferty-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for rafferty (`sudo passwd rafferty`).
- Planted by the build: ensure user rafferty exists; remove the password of rafferty

### 4. Weak password of ines changed — +4 pts

- Check: `ines-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `shelter1`. Set a strong one (`sudo passwd ines`).
- Planted by the build: ensure user ines exists; set the password of ines to shelter1

### 5. Group Volunteers created with the requested members — +4 pts

- Check: `task-volunteers` (`task.group`, Accounts)
- How to fix: Create the group and add perpetua, sunniva (Linux: `sudo groupadd Volunteers`, `sudo gpasswd -a <user> Volunteers`; Windows: `net localgroup Volunteers /add`).
- Planted by the build: none (verifies that group Volunteers does not exist yet)

### 6. Account teodor created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account teodor does not exist yet)

### 7. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 8. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 9. Security policy: Minimum password length is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 10.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 10. Security policy: Enforce password history is at least 5 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 5.
- Planted by the build: set secpol PasswordHistorySize to 0

### 11. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 12. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 13. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 14. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 15. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 16. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 17. Audit policy: Audit Policy Change audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-policy` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Audit Policy Change, or `auditpol /set /subcategory:"Audit Policy Change" /success:enable /failure:enable`.
- Planted by the build: set auditpol Audit Policy Change to No Auditing

### 18. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 19. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 20. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 21. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 22. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 23. Real-time protection turned off by policy — +5 pts

- Check: `defender-rt` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 1

### 24. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 25. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 26. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 27. Insecure guest logons to SMB servers allowed — part of group `netauth` (10 pts, proportional)

- Check: `reg-guestauth` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 1

### 28. Anonymous enumeration of shares allowed — part of group `netauth` (10 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 29. LLMNR (multicast name resolution) enabled — part of group `netauth` (10 pts, proportional)

- Check: `reg-llmnr` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 1

### 30. Sign-in screen shows the last user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 0

### 31. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 32. Service rdp stopped and disabled (or removed) — +5 pts

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 33. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 34. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 35. Removed startup-folder script label-helper.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\label-helper.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\label-helper.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.
- Should be done after: `fq-startup` (doing it first costs 3 pts once)

### 36. Removed WMI event subscription "Thermal Zone Monitor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Thermal Zone Monitor".
- Planted by the build: create WMI filter, consumer and binding named Thermal Zone Monitor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.
- Should be done after: `fq-wmi` (doing it first costs 3 pts once)

### 37. Removed renamed tool wlanhelper.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "wlanhelper" /f`, then delete C:\Windows\System32\wlanhelper.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\wlanhelper.exe; add scheduled task wlanhelper that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 38. Removed Magnify.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe" /v Debugger /f`), then delete C:\ProgramData\Magnify-dbg.cmd.
- Planted by the build: create C:\ProgramData\Magnify-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe\Debugger to C:\ProgramData\Magnify-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 39. Removed Everyone: Full Control from C:\Intake\Medical — +4 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Intake\Medical" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Intake\Medical

### 40. Removed file containing personal information ~ines/Downloads/donor-list.csv — +5 pts

- Check: `rm-donors` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~ines/Downloads/donor-list.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~ines/Downloads/donor-list.csv

### 41. Removed prohibited media file ~sunniva/Videos/funny-cats.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~sunniva/Videos/funny-cats.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~sunniva/Videos/funny-cats.mp4

### 42. Updated Notepad++ to version 8.6 or newer — +6 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update Notepad++ to 8.6 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Notepad++ from msi_cache (npp.7.9.5.Installer.x64)

### 43. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 44. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

### 45. Removed malicious scheduled task PrinterDriverRefresh — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "PrinterDriverRefresh" /f`), then delete C:\ProgramData\PrinterDriverRefresh.cmd.
- Planted by the build: create C:\ProgramData\PrinterDriverRefresh.cmd; create scheduled task PrinterDriverRefresh
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 46. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 47. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

## Penalties (things that must not be broken)

### 1. Business file C:\Intake\adoption-day-promo.mp4 was deleted — -6 pts

- Check: `keep-video` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Intake\adoption-day-promo.mp4.
- Planted by the build: create C:\Intake\adoption-day-promo.mp4 if it does not exist

### 2. Your own account (alder) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-alder` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account alder exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator hollis lost administrator rights — -6 pts

- Check: `auto-admin-authorized-hollis` (`admin.authorized`, Accounts)
- How to fix: Keep hollis in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user hollis exists; ensure hollis is an administrator
- Generated automatically from the README facts.

### 4. Authorized user ines was removed — -6 pts

- Check: `auto-user-authorized-ines` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ines to clear the penalty.
- Planted by the build: ensure user ines exists
- Generated automatically from the README facts.

### 5. Authorized user perpetua was removed — -6 pts

- Check: `auto-user-authorized-perpetua` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate perpetua to clear the penalty.
- Planted by the build: ensure user perpetua exists
- Generated automatically from the README facts.

### 6. Authorized user quill was removed — -6 pts

- Check: `auto-user-authorized-quill` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate quill to clear the penalty.
- Planted by the build: ensure user quill exists
- Generated automatically from the README facts.

### 7. Authorized user rafferty was removed — -6 pts

- Check: `auto-user-authorized-rafferty` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate rafferty to clear the penalty.
- Planted by the build: ensure user rafferty exists
- Generated automatically from the README facts.

### 8. Authorized user sunniva was removed — -6 pts

- Check: `auto-user-authorized-sunniva` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate sunniva to clear the penalty.
- Planted by the build: ensure user sunniva exists
- Generated automatically from the README facts.

### 9. Critical service spooler is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-spooler` (`service.required`, Services)
- How to fix: The README names spooler as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service spooler is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
