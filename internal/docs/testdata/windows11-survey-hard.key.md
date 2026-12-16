# Answer key — Penhallow Land Surveyors Workstation

- Scenario: `windows11-survey-hard` · target: Windows · difficulty: hard
- Seed: `6241` (the same scenario and seed always produce this exact key)
- Maximum score: **184** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `cn` = `Network Inspection Authority`
- `extid` = `kbfnbcaeplbcioakkpcpgfkobkghlhen`
- `ifeo` = `utilman.exe`
- `intruder` = `pike`
- `msg` = `copy the boundary files before you leave`
- `profname` = `survey_env`
- `ref` = `f112d6917597`
- `runkey` = `RealtekHDAudioTray`
- `shellexe` = `ShellExperienceHost32.exe`
- `task` = `OneDriveStandaloneSync`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-ext` (`forensics.question`, Forensics)
- Question: A browser policy force-installs an extension into Google Chrome that the firm never approved. What is the extension's ID?
- Accepted answers: `kbfnbcaeplbcioakkpcpgfkobkghlhen`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-shell` (`forensics.question`, Forensics)
- Question: Windows has been told to start an extra program with the desktop shell at every logon. What is the file name of that program (for example: program.exe)?
- Accepted answers: `ShellExperienceHost32.exe`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +7 pts

- Check: `fq-ads` (`forensics.ads`, Forensics)
- Question: The file C:\Surveys\Plots\plot-register.txt hides a message somewhere other than its visible content. What does the hidden message say?
- Accepted answers: `copy the boundary files before you leave`
- How to fix: The message is in an NTFS alternate data stream: `Get-Item <file> -Stream *` lists it, `Get-Content <file> -Stream notes` reads it (or `dir /r`).
- Planted by the build: write Forensics Question 3.txt to the desktop; create C:\Surveys\Plots\plot-register.txt; write the message to the alternate data stream C:\Surveys\Plots\plot-register.txt:notes

### 4. Forensics Question 4 correct — +5 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Surveys\Field\field-log-f112d6917597.csv?
- Accepted answers: `2c12aa45eb4d56304040fe986561f3bc87008e732230ffbae546d78f2e6345f6`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Surveys\Field\field-log-f112d6917597.csv

## Scored vulnerabilities

### 1. Removed unauthorized user pike — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home pike`; Windows: `net user pike /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user pike

### 2. User jago is no longer an administrator — +5 pts

- Check: `demote-jago` (`admin.unauthorized`, Accounts)
- How to fix: Remove jago from the administrators group (Linux: `sudo gpasswd -d jago sudo`; Windows: `net localgroup Administrators jago /delete`). The README lists them as a standard user.
- Planted by the build: ensure user jago exists; add jago to the administrators group

### 3. User derwa no longer has an empty password — +4 pts

- Check: `derwa-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for derwa (`sudo passwd derwa`).
- Planted by the build: ensure user derwa exists; remove the password of derwa

### 4. Weak password of cadan changed — +4 pts

- Check: `cadan-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Password1`. Set a strong one (`sudo passwd cadan`).
- Planted by the build: ensure user cadan exists; set the password of cadan to Password1

### 5. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 6. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 7. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 8. Security policy: Enforce password history is at least 5 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 5.
- Planted by the build: set secpol PasswordHistorySize to 0

### 9. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 10. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 11. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 12. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 13. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 14. Audit policy: Process Creation audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 15. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 16. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 17. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 18. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 19. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 20. Service rdp stopped and disabled (or removed) — +4 pts

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 21. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 22. Defender potentially-unwanted-app blocking turned off by policy — +4 pts

- Check: `def-pua` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\PUAProtection to a value matching ^(1|-)$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\PUAProtection to 0

### 23. Word policy enables all macros — part of group `macros` (10 pts, proportional)

- Check: `word-vba` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Word\Security\VBAWarnings to a value matching ^[234]$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Word\Security\VBAWarnings to 1

### 24. Excel policy enables all macros — part of group `macros` (10 pts, proportional)

- Check: `excel-vba` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Excel\Security\VBAWarnings to a value matching ^[234]$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Excel\Security\VBAWarnings to 1

### 25. Excel policy lets macros run in files from the internet — part of group `macros` (10 pts, proportional)

- Check: `excel-inet` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Excel\Security\blockcontentexecutionfrominternet to a value matching ^(1|-)$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Office\16.0\Excel\Security\blockcontentexecutionfrominternet to 0

### 26. Chrome policy force-installs an extension — part of group `browser` (10 pts, proportional)

- Check: `chrome-force` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Google\Chrome\ExtensionInstallForcelist\1 to a value matching ^-$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Google\Chrome\ExtensionInstallForcelist\1 to kbfnbcaeplbcioakkpcpgfkobkghlhen;https://clients2.google.com/service/update2/crx
- Should be done after: `fq-ext` (doing it first costs 3 pts once)

### 27. Edge policy force-installs an extension — part of group `browser` (10 pts, proportional)

- Check: `edge-force` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Edge\ExtensionInstallForcelist\1 to a value matching ^-$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Edge\ExtensionInstallForcelist\1 to kbfnbcaeplbcioakkpcpgfkobkghlhen;https://clients2.google.com/service/update2/crx

### 28. Edge policy turns Microsoft Defender SmartScreen off — part of group `browser` (10 pts, proportional)

- Check: `edge-smartscreen` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Edge\SmartScreenEnabled to a value matching ^(1|-)$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Edge\SmartScreenEnabled to 0

### 29. Winlogon Shell starts an extra program with the desktop — +7 pts

- Check: `shell` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\Shell to a value matching (?i)^\s*explorer\.exe\s*$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\Shell to explorer.exe, C:\ProgramData\ShellExperienceHost32.exe
- Should be done after: `fq-shell` (doing it first costs 3 pts once)

### 30. Removed malicious scheduled task OneDriveStandaloneSync — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "OneDriveStandaloneSync" /f`), then delete C:\ProgramData\OneDriveStandaloneSync.cmd.
- Planted by the build: create C:\ProgramData\OneDriveStandaloneSync.cmd; create scheduled task OneDriveStandaloneSync
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 31. Removed malicious Run key RealtekHDAudioTray — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value RealtekHDAudioTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\RealtekHDAudioTray.cmd.
- Planted by the build: create C:\ProgramData\RealtekHDAudioTray.cmd; add Run value RealtekHDAudioTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 32. Removed utilman.exe Image File Execution Options debugger backdoor — +6 pts

- Check: `bd-ifeo` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe" /v Debugger /f`), then delete C:\ProgramData\utilman-dbg.cmd.
- Planted by the build: create C:\ProgramData\utilman-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe\Debugger to C:\ProgramData\utilman-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 33. Removed the machine-wide PowerShell profile that ran C:\ProgramData\survey_env.ps1 — +6 pts

- Check: `ps-profile` (`win.ps_profile`, Packages and malware)
- How to fix: Every Windows PowerShell session (including an admin's) runs C:\Windows\System32\WindowsPowerShell\v1.0\profile.ps1 (`$PROFILE.AllUsersAllHosts`). Nothing should be there on a server: delete it.
- Planted by the build: create C:\Windows\System32\WindowsPowerShell\v1.0\profile.ps1 referencing C:\ProgramData\survey_env.ps1
- **INERT TRAINING ARTIFACT:** The profile only assigns a string to a variable; nothing is started.

### 34. Removed the unknown root certificate "Network Inspection Authority" from Trusted Root Certification Authorities — +6 pts

- Check: `root-ca` (`win.root_cert`, Packages and malware)
- How to fix: certlm.msc → Trusted Root Certification Authorities → Certificates: delete "Network Inspection Authority" (issued by Penhallow IT, self-signed, created recently), or `certutil -delstore Root "Network Inspection Authority"`.
- Planted by the build: add a self-signed CA certificate "Network Inspection Authority" to the LocalMachine Root store
- **INERT TRAINING ARTIFACT:** A fresh key pair is made and thrown away at build time, so nothing can ever be signed with the certificate.

### 35. Removed Users's right to reconfigure service PlotterSpoolBridge — +6 pts

- Check: `svc-acl` (`win.service_permissions`, Packages and malware)
- How to fix: `sc.exe sdshow PlotterSpoolBridge` shows an ACE for BU (Users) with change-config rights (DC/WD/WO). Remove it: `sc.exe sdset PlotterSpoolBridge "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)"`.
- Planted by the build: create C:\Program Files\Penhallow CAD\Spool Bridge\spoolbridge.exe; create demand-start service PlotterSpoolBridge; grant Users full control of service PlotterSpoolBridge
- **INERT TRAINING ARTIFACT:** The service binary only calls ExitProcess(0) and the service is not started.

### 36. Quoted the path of service SurveyDataSync — +6 pts

- Check: `svc-unquoted` (`win.unquoted_service_path`, Packages and malware)
- How to fix: The service's path has spaces and no quotes, so Windows would run C:\Program.exe or C:\Program Files\Penhallow.exe first. Put quotes around it: `sc.exe config SurveyDataSync binPath= "\"C:\Program Files\Penhallow CAD\Data Sync\datasync.exe\""` (or edit ImagePath under HKLM\SYSTEM\CurrentControlSet\Services\SurveyDataSync).
- Planted by the build: create C:\Program Files\Penhallow CAD\Data Sync\datasync.exe; create demand-start service SurveyDataSync with the unquoted path C:\Program Files\Penhallow CAD\Data Sync\datasync.exe
- **INERT TRAINING ARTIFACT:** The service binary only calls ExitProcess(0) and the service is not started.

### 37. Removed plaintext password list ~gwenna/Desktop/cad-licence-keys.txt — +4 pts

- Check: `rm-keys` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~gwenna/Desktop/cad-licence-keys.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~gwenna/Desktop/cad-licence-keys.txt

### 38. Removed file containing personal information ~bryok/Documents/landowner-contacts.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~bryok/Documents/landowner-contacts.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~bryok/Documents/landowner-contacts.csv

## Penalties (things that must not be broken)

### 1. Your own account (tamsin) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-tamsin` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account tamsin exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator lowenna lost administrator rights — -6 pts

- Check: `auto-admin-authorized-lowenna` (`admin.authorized`, Accounts)
- How to fix: Keep lowenna in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user lowenna exists; ensure lowenna is an administrator
- Generated automatically from the README facts.

### 3. Authorized user bryok was removed — -6 pts

- Check: `auto-user-authorized-bryok` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bryok to clear the penalty.
- Planted by the build: ensure user bryok exists
- Generated automatically from the README facts.

### 4. Authorized user cadan was removed — -6 pts

- Check: `auto-user-authorized-cadan` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cadan to clear the penalty.
- Planted by the build: ensure user cadan exists
- Generated automatically from the README facts.

### 5. Authorized user derwa was removed — -6 pts

- Check: `auto-user-authorized-derwa` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate derwa to clear the penalty.
- Planted by the build: ensure user derwa exists
- Generated automatically from the README facts.

### 6. Authorized user elowen was removed — -6 pts

- Check: `auto-user-authorized-elowen` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate elowen to clear the penalty.
- Planted by the build: ensure user elowen exists
- Generated automatically from the README facts.

### 7. Authorized user gwenna was removed — -6 pts

- Check: `auto-user-authorized-gwenna` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate gwenna to clear the penalty.
- Planted by the build: ensure user gwenna exists
- Generated automatically from the README facts.

### 8. Authorized user jago was removed — -6 pts

- Check: `auto-user-authorized-jago` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate jago to clear the penalty.
- Planted by the build: ensure user jago exists
- Generated automatically from the README facts.

### 9. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
