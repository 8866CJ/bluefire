# Answer key — Tidewater Broadband Network Operations Jump Server

- Scenario: `winserver2022-netops-hard` · target: Windows Server · difficulty: hard
- Seed: `8206` (the same scenario and seed always produce this exact key)
- Maximum score: **217** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `SpaceCadet`
- `game2` = `Minesweeper Classic`
- `ifeo` = `Magnify.exe`
- `intruder` = `merrin`
- `lname` = `LineMonitorHealth`
- `msg` = `the capture files hold the customer circuits`
- `port` = `9001`
- `ref` = `fe5a1f9fde79`
- `tool` = `wlanhelper.exe`
- `wmi` = `Interface Counter Sampler`

## Forensics questions

### 1. Forensics Question 1 correct — +8 pts

- Check: `fq-port` (`forensics.question`, Forensics)
- Question: A SYSTEM scheduled task starts a script at boot that listens on a TCP port. Which port?
- Accepted answers: `9001`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-tool` (`forensics.question`, Forensics)
- Question: A program disguised with a Windows-looking name sits in C:\Windows\System32 and is started from an HKLM Run value. What is its file name?
- Accepted answers: `wlanhelper.exe`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~dervla/Documents/oncall-handover.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `the capture files hold the customer circuits`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~dervla/Documents/oncall-handover.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\NetOps\Runbooks\circuit-list-fe5a1f9fde79.txt?
- Accepted answers: `de86299aba23964676ad430100e102dfaf08892eadaa5845e54858192db2fb4f`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\NetOps\Runbooks\circuit-list-fe5a1f9fde79.txt

## Scored vulnerabilities

### 1. Removed unauthorized user merrin — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home merrin`; Windows: `net user merrin /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user merrin

### 2. User aldous is no longer an administrator — +5 pts

- Check: `demote-aldous` (`admin.unauthorized`, Accounts)
- How to fix: Remove aldous from the administrators group (Linux: `sudo gpasswd -d aldous sudo`; Windows: `net localgroup Administrators aldous /delete`). The README lists them as a standard user.
- Planted by the build: ensure user aldous exists; add aldous to the administrators group

### 3. User eamon is no longer an administrator — +4 pts

- Check: `demote-eamon` (`admin.unauthorized`, Accounts)
- How to fix: Remove eamon from the administrators group (Linux: `sudo gpasswd -d eamon sudo`; Windows: `net localgroup Administrators eamon /delete`). The README lists them as a standard user.
- Planted by the build: ensure user eamon exists; add eamon to the administrators group

### 4. User briony no longer has an empty password — +4 pts

- Check: `briony-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for briony (`sudo passwd briony`).
- Planted by the build: ensure user briony exists; remove the password of briony

### 5. Weak password of cormac changed — +4 pts

- Check: `cormac-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `network1`. Set a strong one (`sudo passwd cormac`).
- Planted by the build: ensure user cormac exists; set the password of cormac to network1

### 6. Group NOCEngineers created with the requested members — +4 pts

- Check: `task-noc` (`task.group`, Accounts)
- How to fix: Create the group and add aldous, briony, dervla (Linux: `sudo groupadd NOCEngineers`, `sudo gpasswd -a <user> NOCEngineers`; Windows: `net localgroup NOCEngineers /add`).
- Planted by the build: none (verifies that group NOCEngineers does not exist yet)

### 7. Account gwendolen created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account gwendolen does not exist yet)

### 8. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 9. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 10. Security policy: Minimum password length is at least 14 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 14.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 11. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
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

### 16. Security policy: Reset account lockout counter after is at least 15 — +3 pts

- Check: `lockout-reset` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Reset account lockout counter after" so that the value is at least 15.
- Planted by the build: set secpol ResetLockoutCount to 0

### 17. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 18. Audit policy: Account Lockout audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-lockout` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Account Lockout, or `auditpol /set /subcategory:"Account Lockout" /success:enable /failure:enable`.
- Planted by the build: set auditpol Account Lockout to No Auditing

### 19. Audit policy: Special Logon audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-special` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Special Logon, or `auditpol /set /subcategory:"Special Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Special Logon to No Auditing

### 20. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 21. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 22. RDP security layer allows the weak RDP negotiation — part of group `rdphard` (10 pts, proportional)

- Check: `reg-rdp-sec` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\SecurityLayer to 2.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\SecurityLayer to 0

### 23. RDP minimum encryption level is low — part of group `rdphard` (10 pts, proportional)

- Check: `reg-rdp-enc` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\MinEncryptionLevel to 3.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\MinEncryptionLevel to 1

### 24. Idle RDP sessions never disconnect — part of group `rdphard` (10 pts, proportional)

- Check: `reg-rdp-idle` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\MaxIdleTime to 1800000.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\MaxIdleTime to 0

### 25. RDP drive redirection allowed — part of group `rdphard` (10 pts, proportional)

- Check: `reg-rdp-clip` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\fDisableCdm to 1.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\fDisableCdm to 0

### 26. SMBv1 server disabled — +5 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 27. Anonymous enumeration of shares allowed — +4 pts

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 28. Removed Everyone: Full Control from C:\NetOps\Configs — +5 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\NetOps\Configs" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\NetOps\Configs

### 29. Removed open file share Captures$ — +5 pts

- Check: `open-share` (`win.share`, Packages and malware)
- How to fix: `net share Captures$ /delete` (or Computer Management → Shared Folders).
- Planted by the build: share C:\NetOps\Captures as Captures$ with Everyone: Full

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

### 34. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 35. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 36. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 37. LLMNR name resolution enabled — +4 pts

- Check: `reg-llmnr` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\EnableMulticast to 1

### 38. Removed backdoor listener on port 9001 (task LineMonitorHealth) — +7 pts

- Check: `bd-listen` (`win.listener`, Packages and malware)
- How to fix: `netstat -ano | findstr :9001` shows the process; stop it, `schtasks /delete /tn "LineMonitorHealth" /f`, and delete C:\ProgramData\LineMonitorHealth.ps1.
- Planted by the build: create C:\ProgramData\LineMonitorHealth.ps1; create boot task LineMonitorHealth (SYSTEM) running it; start the task so it listens on 127.0.0.1:9001
- **INERT TRAINING ARTIFACT:** The script only accepts TCP connections on 127.0.0.1 and closes them immediately: no shell, no data, never connects out.
- Should be done after: `fq-port` (doing it first costs 3 pts once)

### 39. Removed renamed tool wlanhelper.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: Delete the Run value wlanhelper under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run and delete C:\Windows\System32\wlanhelper.exe (right-click → Properties → Details shows no Microsoft publisher; `Get-AuthenticodeSignature` says NotSigned).
- Planted by the build: create C:\Windows\System32\wlanhelper.exe; add HKLM Run value wlanhelper that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.
- Should be done after: `fq-tool` (doing it first costs 3 pts once)

### 40. Removed Magnify.exe Image File Execution Options debugger backdoor — +7 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe" /v Debugger /f`), then delete C:\ProgramData\Magnify-dbg.cmd.
- Planted by the build: create C:\ProgramData\Magnify-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\Magnify.exe\Debugger to C:\ProgramData\Magnify-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 41. Removed WMI event subscription "Interface Counter Sampler" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Interface Counter Sampler".
- Planted by the build: create WMI filter, consumer and binding named Interface Counter Sampler
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 42. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 43. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 44. Removed prohibited file ~/Downloads/nmap-7.98-win32.zip — +7 pts

- Check: `no-nmap` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~/Downloads/nmap-7.98-win32.zip. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~/Downloads/nmap-7.98-win32.zip

### 45. Prohibited software LibreWolf removed — +5 pts

- Check: `no-librewolf` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package LibreWolf

### 46. Removed plaintext password list ~eamon/Desktop/switch-passwords.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~eamon/Desktop/switch-passwords.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~eamon/Desktop/switch-passwords.txt

### 47. Removed prohibited media file ~fionnuala/Videos/holiday-clips.mp4 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~fionnuala/Videos/holiday-clips.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~fionnuala/Videos/holiday-clips.mp4

### 48. Removed prohibited file C:\Games\SpaceCadet\SpaceCadet.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\SpaceCadet\SpaceCadet.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\SpaceCadet\SpaceCadet.exe

### 49. Removed prohibited file C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Minesweeper Classic\Minesweeper Classic.exe

## Penalties (things that must not be broken)

### 1. Business file C:\NetOps\Runbooks\fibre-splice-training.mp4 was deleted — -6 pts

- Check: `keep-training` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\NetOps\Runbooks\fibre-splice-training.mp4.
- Planted by the build: create C:\NetOps\Runbooks\fibre-splice-training.mp4 if it does not exist

### 2. Your own account (halcyon) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-halcyon` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account halcyon exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator ottoline lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ottoline` (`admin.authorized`, Accounts)
- How to fix: Keep ottoline in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ottoline exists; ensure ottoline is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator percival lost administrator rights — -6 pts

- Check: `auto-admin-authorized-percival` (`admin.authorized`, Accounts)
- How to fix: Keep percival in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user percival exists; ensure percival is an administrator
- Generated automatically from the README facts.

### 5. Authorized user aldous was removed — -6 pts

- Check: `auto-user-authorized-aldous` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate aldous to clear the penalty.
- Planted by the build: ensure user aldous exists
- Generated automatically from the README facts.

### 6. Authorized user briony was removed — -6 pts

- Check: `auto-user-authorized-briony` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate briony to clear the penalty.
- Planted by the build: ensure user briony exists
- Generated automatically from the README facts.

### 7. Authorized user cormac was removed — -6 pts

- Check: `auto-user-authorized-cormac` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cormac to clear the penalty.
- Planted by the build: ensure user cormac exists
- Generated automatically from the README facts.

### 8. Authorized user dervla was removed — -6 pts

- Check: `auto-user-authorized-dervla` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dervla to clear the penalty.
- Planted by the build: ensure user dervla exists
- Generated automatically from the README facts.

### 9. Authorized user eamon was removed — -6 pts

- Check: `auto-user-authorized-eamon` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate eamon to clear the penalty.
- Planted by the build: ensure user eamon exists
- Generated automatically from the README facts.

### 10. Authorized user fionnuala was removed — -6 pts

- Check: `auto-user-authorized-fionnuala` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fionnuala to clear the penalty.
- Planted by the build: ensure user fionnuala exists
- Generated automatically from the README facts.

### 11. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 12. Required software Wireshark was removed — -6 pts

- Check: `auto-program-required-wireshark` (`program.required`, Packages and malware)
- How to fix: The README lists Wireshark as required or authorized. Reinstall it.
- Planted by the build: install package Wireshark if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
