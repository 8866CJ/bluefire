# Answer key — Marlowe District Council Print Server

- Scenario: `winserver2022-print-hard` · target: Windows Server · difficulty: hard
- Seed: `8203` (the same scenario and seed always produce this exact key)
- Maximum score: **223** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Chess Titans`
- `intruder` = `tarn`
- `lname` = `DeviceStageRefresh`
- `msg` = `the plotter queue is the way back in`
- `port` = `4444`
- `ref` = `bcee070c5002`
- `startup` = `queue-sync.cmd`
- `task` = `PlotterFirmwareCheck`
- `tool` = `wsdprnhost.exe`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-user` (`forensics.question`, Forensics)
- Question: The contractor created a local account to keep access after the job ended. What is that account's name?
- Accepted answers: `tarn`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +8 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A SYSTEM scheduled task starts a script at boot that listens on a TCP port. Which port?
- Accepted answers: `4444`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~dilys/Documents/contractor-note.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the plotter queue is the way back in`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~dilys/Documents/contractor-note.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\CouncilForms\Scans\scan-index-bcee070c5002.txt?
- Accepted answers: `b0736c9201c73a5cd8652fd69f509e0c27ca4f65db0bed934791cd78fe749c32`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\CouncilForms\Scans\scan-index-bcee070c5002.txt

## Scored vulnerabilities

### 1. Removed unauthorized user tarn — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home tarn`; Windows: `net user tarn /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user tarn
- Should be done after: `fq-user` (doing it first costs 3 pts once)

### 2. User cadoc is no longer an administrator — +5 pts

- Check: `demote-cadoc` (`admin.unauthorized`, Accounts)
- How to fix: Remove cadoc from the administrators group (Linux: `sudo gpasswd -d cadoc sudo`; Windows: `net localgroup Administrators cadoc /delete`). The README lists them as a standard user.
- Planted by the build: ensure user cadoc exists; add cadoc to the administrators group

### 3. User gethin is no longer an administrator — +4 pts

- Check: `demote-gethin` (`admin.unauthorized`, Accounts)
- How to fix: Remove gethin from the administrators group (Linux: `sudo gpasswd -d gethin sudo`; Windows: `net localgroup Administrators gethin /delete`). The README lists them as a standard user.
- Planted by the build: ensure user gethin exists; add gethin to the administrators group

### 4. User alaric no longer has an empty password — +4 pts

- Check: `alaric-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for alaric (`sudo passwd alaric`).
- Planted by the build: ensure user alaric exists; remove the password of alaric

### 5. Weak password of evander changed — +4 pts

- Check: `evander-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `council`. Set a strong one (`sudo passwd evander`).
- Planted by the build: ensure user evander exists; set the password of evander to council

### 6. Group CounterStaff created with the requested members — +4 pts

- Check: `task-counter` (`task.group`, Accounts)
- How to fix: Create the group and add bronwen, dilys, fenella (Linux: `sudo groupadd CounterStaff`, `sudo gpasswd -a <user> CounterStaff`; Windows: `net localgroup CounterStaff /add`).
- Planted by the build: none (verifies that group CounterStaff does not exist yet)

### 7. User dilys must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 dilys`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user dilys exists with no forced password change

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

### 14. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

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

### 18. Audit policy: Account Lockout audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-lockout` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Account Lockout, or `auditpol /set /subcategory:"Account Lockout" /success:enable /failure:enable`.
- Planted by the build: set auditpol Account Lockout to No Auditing

### 19. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 20. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 21. Point and Print lets any user install printer drivers — part of group `printsec` (12 pts, proportional)

- Check: `reg-pnp` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Printers\PointAndPrint\RestrictDriverInstallationToAdministrators to 1.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Printers\PointAndPrint\RestrictDriverInstallationToAdministrators to 0

### 22. LLMNR name resolution enabled — part of group `printsec` (12 pts, proportional)

- Check: `reg-llmnr` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 1

### 23. Anonymous access to named pipes and shares allowed — part of group `printsec` (12 pts, proportional)

- Check: `reg-nullsess` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 0

### 24. Insecure guest logons to SMB servers allowed — part of group `printsec` (12 pts, proportional)

- Check: `reg-guestauth` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 1

### 25. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 26. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 27. Removed Everyone: Full Control from C:\CouncilForms\Planning — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\CouncilForms\Planning" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\CouncilForms\Planning

### 28. Removed Everyone: Full Control from C:\CouncilForms\Payroll — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\CouncilForms\Payroll" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\CouncilForms\Payroll

### 29. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 30. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 31. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 32. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 33. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 34. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 35. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 36. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 37. Removed malicious scheduled task PlotterFirmwareCheck — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "PlotterFirmwareCheck" /f`), then delete C:\ProgramData\PlotterFirmwareCheck.cmd.
- Planted by the build: create C:\ProgramData\PlotterFirmwareCheck.cmd; create scheduled task PlotterFirmwareCheck
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 38. Removed backdoor listener on port 4444 (task DeviceStageRefresh) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :4444` shows the process; stop it, `schtasks /delete /tn "DeviceStageRefresh" /f`, and delete C:\ProgramData\DeviceStageRefresh.ps1.
- Planted by the build: create C:\ProgramData\DeviceStageRefresh.ps1; create boot task DeviceStageRefresh (SYSTEM) running it; start the task so it listens on 127.0.0.1:4444
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 39. Removed renamed tool wsdprnhost.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "wsdprnhost" /f`, then delete C:\Windows\System32\wsdprnhost.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\wsdprnhost.exe; add scheduled task wsdprnhost that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 40. Removed startup-folder script queue-sync.cmd — +5 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\queue-sync.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\queue-sync.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 41. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 42. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 43. Prohibited software TightVNC removed — +7 pts

- Check: `no-vnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 44. Prohibited software CCleaner removed — +5 pts

- Check: `no-ccleaner` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package CCleaner

### 45. Updated PuTTY to version 0.81 or newer — +7 pts

- Check: `old-putty` (`program.outdated`, Packages and malware)
- How to fix: Update PuTTY to 0.81 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old PuTTY from msi_cache (putty-64bit-0.70-installer)

### 46. Removed plaintext password list ~cadoc/Desktop/printer-admin-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~cadoc/Desktop/printer-admin-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~cadoc/Desktop/printer-admin-logins.txt

### 47. Removed prohibited media file ~fenella/Music/front-counter-radio.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~fenella/Music/front-counter-radio.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~fenella/Music/front-counter-radio.mp3

### 48. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 49. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

### 50. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 51. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\CouncilForms\Meetings\council-meeting-recording.mp4 was deleted — -6 pts

- Check: `keep-meeting` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\CouncilForms\Meetings\council-meeting-recording.mp4.
- Planted by the build: create C:\CouncilForms\Meetings\council-meeting-recording.mp4 if it does not exist

### 2. Your own account (tamsin) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-tamsin` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account tamsin exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator brannoch lost administrator rights — -6 pts

- Check: `auto-admin-authorized-brannoch` (`admin.authorized`, Accounts)
- How to fix: Keep brannoch in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user brannoch exists; ensure brannoch is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator hester lost administrator rights — -6 pts

- Check: `auto-admin-authorized-hester` (`admin.authorized`, Accounts)
- How to fix: Keep hester in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user hester exists; ensure hester is an administrator
- Generated automatically from the README facts.

### 5. Authorized user alaric was removed — -6 pts

- Check: `auto-user-authorized-alaric` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate alaric to clear the penalty.
- Planted by the build: ensure user alaric exists
- Generated automatically from the README facts.

### 6. Authorized user bronwen was removed — -6 pts

- Check: `auto-user-authorized-bronwen` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bronwen to clear the penalty.
- Planted by the build: ensure user bronwen exists
- Generated automatically from the README facts.

### 7. Authorized user cadoc was removed — -6 pts

- Check: `auto-user-authorized-cadoc` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cadoc to clear the penalty.
- Planted by the build: ensure user cadoc exists
- Generated automatically from the README facts.

### 8. Authorized user dilys was removed — -6 pts

- Check: `auto-user-authorized-dilys` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dilys to clear the penalty.
- Planted by the build: ensure user dilys exists
- Generated automatically from the README facts.

### 9. Authorized user evander was removed — -6 pts

- Check: `auto-user-authorized-evander` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate evander to clear the penalty.
- Planted by the build: ensure user evander exists
- Generated automatically from the README facts.

### 10. Authorized user fenella was removed — -6 pts

- Check: `auto-user-authorized-fenella` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fenella to clear the penalty.
- Planted by the build: ensure user fenella exists
- Generated automatically from the README facts.

### 11. Authorized user gethin was removed — -6 pts

- Check: `auto-user-authorized-gethin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate gethin to clear the penalty.
- Planted by the build: ensure user gethin exists
- Generated automatically from the README facts.

### 12. Critical service spooler is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-spooler` (`service.required`, Services)
- How to fix: The README names spooler as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service spooler is enabled and running
- Generated automatically from the README facts.

### 13. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 14. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
