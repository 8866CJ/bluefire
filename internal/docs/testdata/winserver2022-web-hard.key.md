# Answer key — Harrowgate Transit Authority Web Server

- Scenario: `winserver2022-web-hard` · target: Windows Server · difficulty: hard
- Seed: `8201` (the same scenario and seed always produce this exact key)
- Maximum score: **211** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `Pinball`
- `game2` = `Minesweeper Classic`
- `intruder` = `vex`
- `lname` = `NetAdapterHealthCheck`
- `port` = `5555`
- `ref` = `6521bf009284`
- `task` = `W3SVCHealthProbe`
- `tool` = `nvhostsvc.exe`
- `wmi` = `Event Log Compactor`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-intruder` (`forensics.question`, Forensics)
- Question: The attacker created a local account to get back in. What is that account's name?
- Accepted answers: `vex`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `W3SVCHealthProbe`, `\W3SVCHealthProbe`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +8 pts

- Check: `fq-wmi` (`forensics.question`, Forensics)
- Question: A permanent WMI event subscription runs a command on a timer. What is the name of its event filter?
- Accepted answers: `Event Log Compactor`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\inetpub\wwwroot\alerts\alert-6521bf009284.txt?
- Accepted answers: `7ec3273c755863d55d5f6bf096176628c54febc90f4495ae23945049ee5c9bd5`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\inetpub\wwwroot\alerts\alert-6521bf009284.txt

## Scored vulnerabilities

### 1. Removed unauthorized user vex — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home vex`; Windows: `net user vex /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user vex
- Should be done after: `fq-intruder` (doing it first costs 3 pts once)

### 2. User jory is no longer an administrator — +5 pts

- Check: `demote-jory` (`admin.unauthorized`, Accounts)
- How to fix: Remove jory from the administrators group (Linux: `sudo gpasswd -d jory sudo`; Windows: `net localgroup Administrators jory /delete`). The README lists them as a standard user.
- Planted by the build: ensure user jory exists; add jory to the administrators group

### 3. User corwin no longer has an empty password — +4 pts

- Check: `corwin-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for corwin (`sudo passwd corwin`).
- Planted by the build: ensure user corwin exists; remove the password of corwin

### 4. Weak password of elspeth changed — +4 pts

- Check: `elspeth-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Summer2025`. Set a strong one (`sudo passwd elspeth`).
- Planted by the build: ensure user elspeth exists; set the password of elspeth to Summer2025

### 5. Group WebPublishers created with the requested members — +4 pts

- Check: `task-webteam` (`task.group`, Accounts)
- How to fix: Create the group and add agathe, elspeth (Linux: `sudo groupadd WebPublishers`, `sudo gpasswd -a <user> WebPublishers`; Windows: `net localgroup WebPublishers /add`).
- Planted by the build: none (verifies that group WebPublishers does not exist yet)

### 6. User agathe must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 agathe`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user agathe exists with no forced password change

### 7. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 8. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 9. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 10. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 11. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 12. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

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

### 16. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 17. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 18. Audit policy: Special Logon audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-special` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Special Logon, or `auditpol /set /subcategory:"Special Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Special Logon to No Auditing

### 19. IIS directory browsing disabled — +6 pts

- Check: `iis-browse` (`win.iis`, Service hardening)
- How to fix: IIS Manager → site → Directory Browsing → Disable.
- Planted by the build: set iis directoryBrowse to true

### 20. IIS FTP anonymous authentication disabled — +6 pts

- Check: `ftp-anon` (`win.iis`, Service hardening)
- How to fix: IIS Manager → server → FTP Authentication → disable Anonymous Authentication.
- Planted by the build: set iis ftpAnonymous to true

### 21. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 22. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 23. Removed Everyone: Full Control from C:\inetpub\wwwroot\alerts — +5 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\inetpub\wwwroot\alerts" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\inetpub\wwwroot\alerts

### 24. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 25. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 26. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 27. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 28. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 29. WDigest keeps plaintext passwords in memory — part of group `lsa` (12 pts, proportional)

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 30. LM password hashes are stored — part of group `lsa` (12 pts, proportional)

- Check: `reg-lmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 31. LAN Manager authentication level allows LM/NTLMv1 — part of group `lsa` (12 pts, proportional)

- Check: `reg-ntlm` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 1

### 32. Anonymous enumeration of SAM accounts allowed — part of group `lsa` (12 pts, proportional)

- Check: `reg-anonsam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymousSAM to 0

### 33. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 34. Removed malicious scheduled task W3SVCHealthProbe — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "W3SVCHealthProbe" /f`), then delete C:\ProgramData\W3SVCHealthProbe.cmd.
- Planted by the build: create C:\ProgramData\W3SVCHealthProbe.cmd; create scheduled task W3SVCHealthProbe
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 35. Removed WMI event subscription "Event Log Compactor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Event Log Compactor".
- Planted by the build: create WMI filter, consumer and binding named Event Log Compactor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.
- Should be done after: `fq-wmi` (doing it first costs 3 pts once)

### 36. Removed renamed tool nvhostsvc.exe from System32 and its launcher — +5 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: Delete the Run value nvhostsvc under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run and delete C:\Windows\System32\nvhostsvc.exe (right-click → Properties → Details shows no Microsoft publisher; `Get-AuthenticodeSignature` says NotSigned).
- Planted by the build: create C:\Windows\System32\nvhostsvc.exe; add HKLM Run value nvhostsvc that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 37. Removed backdoor listener on port 5555 (task NetAdapterHealthCheck) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :5555` shows the process; stop it, `schtasks /delete /tn "NetAdapterHealthCheck" /f`, and delete C:\ProgramData\NetAdapterHealthCheck.ps1.
- Planted by the build: create C:\ProgramData\NetAdapterHealthCheck.ps1; create boot task NetAdapterHealthCheck (SYSTEM) running it; start the task so it listens on 127.0.0.1:5555
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.

### 38. Service spooler stopped and disabled (or removed) — +4 pts

- Check: `no-spooler` (`service.prohibited`, Services)
- How to fix: The README does not list spooler as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service spooler is enabled and running

### 39. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 40. Removed plaintext password list ~jory/Desktop/ftp-accounts.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~jory/Desktop/ftp-accounts.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~jory/Desktop/ftp-accounts.txt

### 41. Updated 7-Zip to version 24.08 or newer — +6 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update 7-Zip to 24.08 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old 7-Zip from msi_cache (7z1900-x64)

### 42. Removed prohibited file C:\Games\Pinball\Pinball.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Pinball\Pinball.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Pinball\Pinball.exe

### 43. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

### 44. Removed malicious Run key W3SVCMonitor — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value W3SVCMonitor under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\W3SVCMonitor.cmd.
- Planted by the build: create C:\ProgramData\W3SVCMonitor.cmd; add Run value W3SVCMonitor
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 45. Removed open file share wwwroot$ — +5 pts

- Check: `bd-share` (`win.share`, Packages and malware)
- How to fix: `net share wwwroot$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\inetpub\upload as wwwroot$ with Everyone: Full

### 46. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 47. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

## Penalties (things that must not be broken)

### 1. Business file C:\inetpub\wwwroot\media\how-to-ride.mp4 was deleted — -6 pts

- Check: `keep-video` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\inetpub\wwwroot\media\how-to-ride.mp4.
- Planted by the build: create C:\inetpub\wwwroot\media\how-to-ride.mp4 if it does not exist

### 2. Your own account (bramble) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-bramble` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account bramble exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator idony lost administrator rights — -6 pts

- Check: `auto-admin-authorized-idony` (`admin.authorized`, Accounts)
- How to fix: Keep idony in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user idony exists; ensure idony is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator lucan lost administrator rights — -6 pts

- Check: `auto-admin-authorized-lucan` (`admin.authorized`, Accounts)
- How to fix: Keep lucan in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user lucan exists; ensure lucan is an administrator
- Generated automatically from the README facts.

### 5. Authorized user agathe was removed — -6 pts

- Check: `auto-user-authorized-agathe` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate agathe to clear the penalty.
- Planted by the build: ensure user agathe exists
- Generated automatically from the README facts.

### 6. Authorized user corwin was removed — -6 pts

- Check: `auto-user-authorized-corwin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate corwin to clear the penalty.
- Planted by the build: ensure user corwin exists
- Generated automatically from the README facts.

### 7. Authorized user elspeth was removed — -6 pts

- Check: `auto-user-authorized-elspeth` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate elspeth to clear the penalty.
- Planted by the build: ensure user elspeth exists
- Generated automatically from the README facts.

### 8. Authorized user jory was removed — -6 pts

- Check: `auto-user-authorized-jory` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate jory to clear the penalty.
- Planted by the build: ensure user jory exists
- Generated automatically from the README facts.

### 9. Critical service iis is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-iis` (`service.required`, Services)
- How to fix: The README names iis as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service iis is enabled and running
- Generated automatically from the README facts.

### 10. Critical service ftp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-ftp` (`service.required`, Services)
- How to fix: The README names ftp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ftp is enabled and running
- Generated automatically from the README facts.

### 11. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
