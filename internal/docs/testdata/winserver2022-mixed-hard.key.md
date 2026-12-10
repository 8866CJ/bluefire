# Answer key — Linden Falls Municipal Services Server

- Scenario: `winserver2022-mixed-hard` · target: Windows Server · difficulty: hard
- Seed: `8203` (the same scenario and seed always produce this exact key)
- Maximum score: **313** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Chess Titans`
- `ifeo` = `osk.exe`
- `intruder` = `tarn`
- `intruder2` = `quillon`
- `lname` = `TimeSyncProbe`
- `msg` = `the portal login page is the easiest way in`
- `port` = `4444`
- `ref` = `bcee070c5002`
- `runkey` = `IntelGraphicsTray`
- `share` = `Scans$`
- `startup` = `cert-renew-helper.cmd`
- `svc` = `PrintSpoolerAssist`
- `task` = `PermitIndexRefresh`
- `tool` = `dwmhostsvc.exe`
- `wmi` = `NTP Drift Monitor`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `PermitIndexRefresh`, `\PermitIndexRefresh`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +8 pts

- Check: `fq-wmi` (`forensics.question`, Forensics)
- Question: A permanent WMI event subscription runs a command on a timer. What is the name of its event filter?
- Accepted answers: `NTP Drift Monitor`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-share` (`forensics.question`, Forensics)
- Question: One folder is shared with Everyone: Full Control under a hidden share name. What is the share name?
- Accepted answers: `Scans$`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +7 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A hidden script listens on a TCP port on this server. Which port number?
- Accepted answers: `4444`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 4.txt to the desktop

### 5. Forensics Question 5 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~cormac/Documents/readme-later.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the portal login page is the easiest way in`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 5.txt to the desktop; create ~cormac/Documents/readme-later.txt

### 6. Forensics Question 6 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Departments\Clerk\permit-batch-bcee070c5002.txt?
- Accepted answers: `3ef7c6399b0f778b6020639a465ce6d165c001fa60b3b2cb9add6b832960c2e3`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 6.txt to the desktop; create C:\Departments\Clerk\permit-batch-bcee070c5002.txt

## Scored vulnerabilities

### 1. Removed unauthorized user tarn — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home tarn`; Windows: `net user tarn /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user tarn

### 2. Removed unauthorized user quillon — +4 pts

- Check: `rm-intruder2` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home quillon`; Windows: `net user quillon /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user quillon

### 3. User cormac is no longer an administrator — +5 pts

- Check: `demote-cormac` (`admin.unauthorized`, Accounts)
- How to fix: Remove cormac from the administrators group (Linux: `sudo gpasswd -d cormac sudo`; Windows: `net localgroup Administrators cormac /delete`). The README lists them as a standard user.
- Planted by the build: ensure user cormac exists; add cormac to the administrators group

### 4. User delia is no longer an administrator — +5 pts

- Check: `demote-delia` (`admin.unauthorized`, Accounts)
- How to fix: Remove delia from the administrators group (Linux: `sudo gpasswd -d delia sudo`; Windows: `net localgroup Administrators delia /delete`). The README lists them as a standard user.
- Planted by the build: ensure user delia exists; add delia to the administrators group

### 5. User aldous no longer has an empty password — +4 pts

- Check: `aldous-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for aldous (`sudo passwd aldous`).
- Planted by the build: ensure user aldous exists; remove the password of aldous

### 6. Weak password of brigid changed — +4 pts

- Check: `brigid-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Welcome2024`. Set a strong one (`sudo passwd brigid`).
- Planted by the build: ensure user brigid exists; set the password of brigid to Welcome2024

### 7. Weak password of ewan changed — +4 pts

- Check: `ewan-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `linden`. Set a strong one (`sudo passwd ewan`).
- Planted by the build: ensure user ewan exists; set the password of ewan to linden

### 8. Group PermitClerks created with the requested members — +4 pts

- Check: `task-clerks` (`task.group`, Accounts)
- How to fix: Create the group and add aldous, brigid, fenella (Linux: `sudo groupadd PermitClerks`, `sudo gpasswd -a <user> PermitClerks`; Windows: `net localgroup PermitClerks /add`).
- Planted by the build: none (verifies that group PermitClerks does not exist yet)

### 9. Account hartley created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account hartley does not exist yet)

### 10. User fenella must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 fenella`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user fenella exists with no forced password change

### 11. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 12. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 13. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 14. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 15. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 16. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 17. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

### 18. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 19. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 20. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 21. Audit policy: Logon audits Success and Failure — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 22. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 23. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 24. Audit policy: Security Group Management audits Success and Failure — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-groups` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Security Group Management, or `auditpol /set /subcategory:"Security Group Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol Security Group Management to No Auditing

### 25. Audit policy: File Share audits a value matching Failure — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-share` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File Share, or `auditpol /set /subcategory:"File Share" /success:enable /failure:enable`.
- Planted by the build: set auditpol File Share to No Auditing

### 26. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (9 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 27. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 28. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 29. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 30. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 31. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 32. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 33. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 34. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 35. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 36. IIS directory browsing disabled — +6 pts

- Check: `iis-browse` (`win.iis`, Service hardening)
- How to fix: IIS Manager → site → Directory Browsing → Disable.
- Planted by the build: set iis directoryBrowse to true

### 37. WDigest keeps plaintext passwords in memory — part of group `lsa` (12 pts, proportional)

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 38. LM password hashes are stored — part of group `lsa` (12 pts, proportional)

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 39. LAN Manager authentication level allows LM/NTLMv1 — part of group `lsa` (12 pts, proportional)

- Check: `reg-ntlm` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 1

### 40. Anonymous enumeration of SAM accounts allowed — part of group `lsa` (12 pts, proportional)

- Check: `reg-anonsam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 0

### 41. SMB server does not require signing — part of group `smbhard` (10 pts, proportional)

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 42. Anonymous enumeration of shares allowed — part of group `smbhard` (10 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 43. Anonymous access to named pipes and shares allowed — part of group `smbhard` (10 pts, proportional)

- Check: `reg-nullsess` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RestrictNullSessAccess to 0

### 44. SMBv1 server disabled — part of group `smbhard` (10 pts, proportional)

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 45. LLMNR (multicast name resolution) enabled — +3 pts

- Check: `reg-llmnr` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 1

### 46. AutoRun allowed on all drives — +3 pts

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 145

### 47. Sign-in screen shows the last user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 0

### 48. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 49. Removed malicious scheduled task PermitIndexRefresh — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "PermitIndexRefresh" /f`), then delete C:\ProgramData\PermitIndexRefresh.cmd.
- Planted by the build: create C:\ProgramData\PermitIndexRefresh.cmd; create scheduled task PermitIndexRefresh
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 50. Removed malicious Run key IntelGraphicsTray — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value IntelGraphicsTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\IntelGraphicsTray.cmd.
- Planted by the build: create C:\ProgramData\IntelGraphicsTray.cmd; add Run value IntelGraphicsTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 51. Removed startup-folder script cert-renew-helper.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\cert-renew-helper.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\cert-renew-helper.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 52. Removed WMI event subscription "NTP Drift Monitor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "NTP Drift Monitor".
- Planted by the build: create WMI filter, consumer and binding named NTP Drift Monitor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.
- Should be done after: `fq-wmi` (doing it first costs 3 pts once)

### 53. Removed or disabled malicious service PrintSpoolerAssist — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete PrintSpoolerAssist`), then delete C:\ProgramData\PrintSpoolerAssist.cmd.
- Planted by the build: create C:\ProgramData\PrintSpoolerAssist.cmd; create automatic service PrintSpoolerAssist ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\PrintSpoolerAssist.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 54. Removed osk.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe" /v Debugger /f`), then delete C:\ProgramData\osk-dbg.cmd.
- Planted by the build: create C:\ProgramData\osk-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\osk.exe\Debugger to C:\ProgramData\osk-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 55. Removed renamed tool dwmhostsvc.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: `schtasks /delete /tn "dwmhostsvc" /f`, then delete C:\Windows\System32\dwmhostsvc.exe (it is unsigned and has no Microsoft publisher).
- Planted by the build: create C:\Windows\System32\dwmhostsvc.exe; add scheduled task dwmhostsvc that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 56. Removed backdoor listener on port 4444 (task TimeSyncProbe) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :4444` shows the process; stop it, `schtasks /delete /tn "TimeSyncProbe" /f`, and delete C:\ProgramData\TimeSyncProbe.ps1.
- Planted by the build: create C:\ProgramData\TimeSyncProbe.ps1; create boot task TimeSyncProbe (SYSTEM) running it; start the task so it listens on 127.0.0.1:4444
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 57. Removed open file share Scans$ — +6 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Scans$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Departments\Archive as Scans$ with Everyone: Full
- Should be done after: `fq-share` (doing it first costs 3 pts once)

### 58. Removed Everyone: Full Control from C:\Departments\HR — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Departments\HR" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Departments\HR

### 59. Removed Everyone: Full Control from C:\inetpub\wwwroot\uploads — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\inetpub\wwwroot\uploads" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\inetpub\wwwroot\uploads

### 60. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 61. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 62. Service upnp stopped and disabled (or removed) — +3 pts

- Check: `no-upnp` (`service.prohibited`, Services)
- How to fix: The README does not list upnp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service upnp is enabled and running

### 63. Removed plaintext password list ~delia/Desktop/portal-admin-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~delia/Desktop/portal-admin-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~delia/Desktop/portal-admin-logins.txt

### 64. Removed file containing personal information ~cormac/Downloads/resident-export.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~cormac/Downloads/resident-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~cormac/Downloads/resident-export.csv

### 65. Removed prohibited media file ~ewan/Videos/lunch-break-clips.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~ewan/Videos/lunch-break-clips.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~ewan/Videos/lunch-break-clips.mp4

### 66. Updated 7-Zip to version 24.08 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update 7-Zip to 24.08 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old 7-Zip from msi_cache (7z1900-x64)

### 67. Prohibited software TightVNC removed — +4 pts

- Check: `no-tightvnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 68. Prohibited software qBittorrent removed — +3 pts

- Check: `no-qbit` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 69. Removed prohibited file ~/Downloads/nmap-7.98-win32.zip — +4 pts

- Check: `no-nmap` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Downloads/nmap-7.98-win32.zip. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~/Downloads/nmap-7.98-win32.zip

### 70. Prohibited software WinRAR removed — +3 pts

- Check: `no-winrar` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package WinRAR

### 71. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 72. Removed prohibited file C:\Program Files\Chess Titans\Chess Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Chess Titans\Chess Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Chess Titans\Chess Titans.exe

### 73. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 74. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\inetpub\wwwroot\media\council-meeting-recording.mp4 was deleted — -6 pts

- Check: `keep-video` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\inetpub\wwwroot\media\council-meeting-recording.mp4.
- Planted by the build: create C:\inetpub\wwwroot\media\council-meeting-recording.mp4 if it does not exist

### 2. Your own account (thistle) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-thistle` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account thistle exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator wynne lost administrator rights — -6 pts

- Check: `auto-admin-authorized-wynne` (`admin.authorized`, Accounts)
- How to fix: Keep wynne in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user wynne exists; ensure wynne is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator osmund lost administrator rights — -6 pts

- Check: `auto-admin-authorized-osmund` (`admin.authorized`, Accounts)
- How to fix: Keep osmund in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user osmund exists; ensure osmund is an administrator
- Generated automatically from the README facts.

### 5. Authorized user aldous was removed — -6 pts

- Check: `auto-user-authorized-aldous` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate aldous to clear the penalty.
- Planted by the build: ensure user aldous exists
- Generated automatically from the README facts.

### 6. Authorized user brigid was removed — -6 pts

- Check: `auto-user-authorized-brigid` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate brigid to clear the penalty.
- Planted by the build: ensure user brigid exists
- Generated automatically from the README facts.

### 7. Authorized user cormac was removed — -6 pts

- Check: `auto-user-authorized-cormac` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cormac to clear the penalty.
- Planted by the build: ensure user cormac exists
- Generated automatically from the README facts.

### 8. Authorized user delia was removed — -6 pts

- Check: `auto-user-authorized-delia` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate delia to clear the penalty.
- Planted by the build: ensure user delia exists
- Generated automatically from the README facts.

### 9. Authorized user ewan was removed — -6 pts

- Check: `auto-user-authorized-ewan` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ewan to clear the penalty.
- Planted by the build: ensure user ewan exists
- Generated automatically from the README facts.

### 10. Authorized user fenella was removed — -6 pts

- Check: `auto-user-authorized-fenella` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fenella to clear the penalty.
- Planted by the build: ensure user fenella exists
- Generated automatically from the README facts.

### 11. Critical service iis is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-iis` (`service.required`, Services)
- How to fix: The README names iis as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service iis is enabled and running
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

### 14. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
