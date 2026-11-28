# Answer key — Ashgrove County Records Server

- Scenario: `winserver2022-medium` · target: Windows Server · difficulty: medium
- Seed: `7007` (the same scenario and seed always produce this exact key)
- Maximum score: **124** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `intruder` = `rook`
- `ref` = `a8609b0d3e`
- `task` = `AdobeFlashSync`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script from C:\ProgramData at every logon. What is the task's name?
- Accepted answers: `AdobeFlashSync`, `\AdobeFlashSync`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Records\index-a8609b0d3e.txt?
- Accepted answers: `e7ff7d405dac95dd8d0fbf15c604b3961132ade67665bf89dc879c18f2a5a77a`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 2.txt to the desktop; create C:\Records\index-a8609b0d3e.txt

## Scored vulnerabilities

### 1. Removed unauthorized user rook — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home rook`; Windows: `net user rook /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user rook

### 2. User lowell is no longer an administrator — +4 pts

- Check: `demote-lowell` (`admin.unauthorized`, Accounts)
- How to fix: Remove lowell from the administrators group (Linux: `sudo gpasswd -d lowell sudo`; Windows: `net localgroup Administrators lowell /delete`). The README lists them as a standard user.
- Planted by the build: ensure user lowell exists; add lowell to the administrators group

### 3. User dmitri no longer has an empty password — +4 pts

- Check: `dmitri-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for dmitri (`sudo passwd dmitri`).
- Planted by the build: ensure user dmitri exists; remove the password of dmitri

### 4. Group DeedClerks created with the requested members — +4 pts

- Check: `clerks` (`task.group`, Accounts)
- How to fix: Create the group and add dmitri, saoirse (Linux: `sudo groupadd DeedClerks`, `sudo gpasswd -a <user> DeedClerks`; Windows: `net localgroup DeedClerks /add`).
- Planted by the build: none (verifies that group DeedClerks does not exist yet)

### 5. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 6. Security policy: Enforce password history is at least 5 — part of group `passwords` (12 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 5.
- Planted by the build: set secpol PasswordHistorySize to 0

### 7. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (12 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 8. Security policy: Minimum password length is at least 10 — part of group `passwords` (12 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 10.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 9. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (12 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 10. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 11. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 12. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 13. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 14. IIS directory browsing disabled — +5 pts

- Check: `iis-browse` (`win.iis`, Service hardening)
- How to fix: IIS Manager → site → Directory Browsing → Disable.
- Planted by the build: set iis directoryBrowse to true

### 15. IIS FTP anonymous authentication disabled — +5 pts

- Check: `ftp-anon` (`win.iis`, Service hardening)
- How to fix: IIS Manager → server → FTP Authentication → disable Anonymous Authentication.
- Planted by the build: set iis ftpAnonymous to true

### 16. Removed open file share Scans$ — +5 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Scans$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\Scans as Scans$ with Everyone: Full

### 17. Removed Everyone: Full Control from C:\Records\Sealed — +5 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Records\Sealed" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Records\Sealed

### 18. Service spooler stopped and disabled (or removed) — +5 pts

- Check: `no-spooler` (`service.prohibited`, Services)
- How to fix: The README does not list spooler as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service spooler is enabled and running

### 19. Windows Defender Firewall on for the public profile — +4 pts

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 20. Defender real-time protection on — +4 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 21. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0

### 22. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 23. Removed malicious scheduled task AdobeFlashSync — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "AdobeFlashSync" /f`), then delete C:\ProgramData\AdobeFlashSync.cmd.
- Planted by the build: create C:\ProgramData\AdobeFlashSync.cmd; create scheduled task AdobeFlashSync
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 24. Removed WMI event subscription "Display Calibration Monitor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Display Calibration Monitor".
- Planted by the build: create WMI filter, consumer and binding named Display Calibration Monitor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 25. Removed startup-folder script sync-helper.cmd — +5 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\sync-helper.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\sync-helper.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 26. Removed malicious Run key SecurityHealthTray — +5 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value SecurityHealthTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\SecurityHealthTray.cmd.
- Planted by the build: create C:\ProgramData\SecurityHealthTray.cmd; add Run value SecurityHealthTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

## Penalties (things that must not be broken)

### 1. Business file C:\Records\council-2025-03.mp4 was deleted — -5 pts

- Check: `keep-record` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Records\council-2025-03.mp4.
- Planted by the build: create C:\Records\council-2025-03.mp4 if it does not exist

### 2. Your own account (wren) was locked, demoted or removed — -5 pts

- Check: `auto-user-you-wren` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wren exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator halloran lost administrator rights — -5 pts

- Check: `auto-admin-authorized-halloran` (`admin.authorized`, Accounts)
- How to fix: Keep halloran in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user halloran exists; ensure halloran is an administrator
- Generated automatically from the README facts.

### 4. Authorized user dmitri was removed — -5 pts

- Check: `auto-user-authorized-dmitri` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dmitri to clear the penalty.
- Planted by the build: ensure user dmitri exists
- Generated automatically from the README facts.

### 5. Authorized user saoirse was removed — -5 pts

- Check: `auto-user-authorized-saoirse` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate saoirse to clear the penalty.
- Planted by the build: ensure user saoirse exists
- Generated automatically from the README facts.

### 6. Authorized user lowell was removed — -5 pts

- Check: `auto-user-authorized-lowell` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate lowell to clear the penalty.
- Planted by the build: ensure user lowell exists
- Generated automatically from the README facts.

### 7. Critical service iis is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-iis` (`service.required`, Services)
- How to fix: The README names iis as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service iis is enabled and running
- Generated automatically from the README facts.

### 8. Critical service smb is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 9. Critical service rdp is stopped, disabled or removed — -5 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 5 pts each time it is detected.
