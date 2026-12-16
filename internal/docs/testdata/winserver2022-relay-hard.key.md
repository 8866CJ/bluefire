# Answer key — Kestrel Freight Relay Server

- Scenario: `winserver2022-relay-hard` · target: Windows Server · difficulty: hard
- Seed: `6611` (the same scenario and seed always produce this exact key)
- Maximum score: **230** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `acname` = `CertFilter`
- `aidll` = `msimg64.dll`
- `bitsjob` = `EdgeComponentPrefetch`
- `exdir` = `C:\ProgramData\RelayCache`
- `intruder` = `pike`
- `msg` = `do not reboot until friday`
- `nshelper` = `ifmonx`
- `ref` = `a59b9a60bf2f`
- `spexe` = `dumpsvc.exe`
- `svc` = `RelayPerfAgent`
- `uiexe` = `wininitx.exe`
- `wmi` = `Queue Depth Watcher`

## Forensics questions

### 1. Forensics Question 1 correct — +8 pts

- Check: `fq-netsh` (`forensics.question`, Forensics)
- Question: A helper DLL was registered with netsh so that it loads every time netsh runs. What is the helper's registered name?
- Accepted answers: `ifmonx`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +8 pts

- Check: `fq-userinit` (`forensics.question`, Forensics)
- Question: Windows now starts an extra program for every user at logon, through the same setting that starts userinit.exe. What is that program's file name?
- Accepted answers: `wininitx.exe`, `C:\Windows\System32\wininitx.exe`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +7 pts

- Check: `fq-exclusion` (`forensics.question`, Forensics)
- Question: Microsoft Defender has been told by policy to skip one folder. What is the full path of that folder?
- Accepted answers: `C:\ProgramData\RelayCache`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 3.txt to the desktop

### 4. Forensics Question 4 correct — +5 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~delphine/Documents/handover.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `do not reboot until friday`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 4.txt to the desktop; create ~delphine/Documents/handover.txt

### 5. Forensics Question 5 correct — +5 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Relay\Offers\offer-batch-a59b9a60bf2f.json?
- Accepted answers: `0a622d0a6812414a3d11447125ef5cbef7b5beaca393cf527eaa2578c5424b94`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 5.txt to the desktop; create C:\Relay\Offers\offer-batch-a59b9a60bf2f.json

## Scored vulnerabilities

### 1. Removed unauthorized user pike — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home pike`; Windows: `net user pike /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user pike

### 2. User esmond is no longer an administrator — +5 pts

- Check: `demote-esmond` (`admin.unauthorized`, Accounts)
- How to fix: Remove esmond from the administrators group (Linux: `sudo gpasswd -d esmond sudo`; Windows: `net localgroup Administrators esmond /delete`). The README lists them as a standard user.
- Planted by the build: ensure user esmond exists; add esmond to the administrators group

### 3. User corwin no longer has an empty password — +4 pts

- Check: `corwin-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for corwin (`sudo passwd corwin`).
- Planted by the build: ensure user corwin exists; remove the password of corwin

### 4. Weak password of hamish changed — +4 pts

- Check: `hamish-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `freight`. Set a strong one (`sudo passwd hamish`).
- Planted by the build: ensure user hamish exists; set the password of hamish to freight

### 5. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 6. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 7. Security policy: Minimum password length is at least 12 — part of group `passwords` (12 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 4

### 8. Security policy: Enforce password history is at least 10 — part of group `passwords` (12 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 9. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (12 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 10. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (12 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

### 11. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 12. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 13. Audit policy: Special Logon audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-special` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Special Logon, or `auditpol /set /subcategory:"Special Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Special Logon to No Auditing

### 14. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 15. Audit policy: Audit Policy Change audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-policy` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Audit Policy Change, or `auditpol /set /subcategory:"Audit Policy Change" /success:enable /failure:enable`.
- Planted by the build: set auditpol Audit Policy Change to No Auditing

### 16. WinRM service accepts unencrypted traffic — part of group `remote` (15 pts, proportional)

- Check: `winrm-unenc` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\AllowUnencryptedTraffic to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\AllowUnencryptedTraffic to 1

### 17. WinRM service accepts Basic authentication — part of group `remote` (15 pts, proportional)

- Check: `winrm-basic` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\AllowBasic to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\AllowBasic to 1

### 18. WinRM lets plug-ins store RunAs credentials — part of group `remote` (15 pts, proportional)

- Check: `winrm-runas` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\DisableRunAs to 1.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WinRM\Service\DisableRunAs to 0

### 19. Remote Desktop sessions can be shadowed with full control and no consent — part of group `remote` (15 pts, proportional)

- Check: `rdp-shadow` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\Shadow to a value matching ^[013]$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\Shadow to 2

### 20. Remote Desktop uses the legacy RDP security layer (no TLS) — part of group `remote` (15 pts, proportional)

- Check: `rdp-seclayer` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\SecurityLayer to 2.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\SecurityLayer to 0

### 21. Remote Desktop encryption level set to Low — part of group `remote` (15 pts, proportional)

- Check: `rdp-encrypt` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\MinEncryptionLevel to at least 3.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows NT\Terminal Services\MinEncryptionLevel to 1

### 22. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

### 23. LAN Manager authentication level allows LM and NTLMv1 — part of group `netauth` (15 pts, proportional)

- Check: `ntlm-level` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to at least 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 1

### 24. LM hashes of passwords are stored — part of group `netauth` (15 pts, proportional)

- Check: `nolmhash` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\NoLMHash to 0

### 25. Anonymous users can list accounts and shares — part of group `netauth` (15 pts, proportional)

- Check: `anon-sam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 26. Anonymous users get the Everyone group's permissions — part of group `netauth` (15 pts, proportional)

- Check: `anon-everyone` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\EveryoneIncludesAnonymous to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\EveryoneIncludesAnonymous to 1

### 27. SMB server does not require signing — part of group `netauth` (15 pts, proportional)

- Check: `smb-sign` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 28. Local administrators get a full token over the network (pass-the-hash) — part of group `netauth` (15 pts, proportional)

- Check: `uac-remote` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\LocalAccountTokenFilterPolicy to 0.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\LocalAccountTokenFilterPolicy to 1

### 29. SMBv1 server disabled — +4 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 30. Winlogon Userinit starts an extra program at every logon — +7 pts

- Check: `userinit` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\Userinit to a value matching (?i)^\s*c:\\windows\\system32\\userinit\.exe\s*,?\s*$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\Userinit to C:\Windows\system32\userinit.exe,C:\Windows\System32\wininitx.exe,
- Should be done after: `fq-userinit` (doing it first costs 3 pts once)

### 31. Unknown netsh helper DLL registered — +7 pts

- Check: `netsh-helper` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\NetSh\ifmonx to a value matching ^-?$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\NetSh\ifmonx to C:\ProgramData\ifmonx.dll
- Should be done after: `fq-netsh` (doing it first costs 3 pts once)

### 32. AppInit DLLs are loaded into every GUI program — part of group `hijack` (12 pts, proportional)

- Check: `appinit-load` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\LoadAppInit_DLLs to 0.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\LoadAppInit_DLLs to 1

### 33. AppInit_DLLs lists an unknown DLL — part of group `hijack` (12 pts, proportional)

- Check: `appinit-dlls` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\AppInit_DLLs to a value matching ^\s*-?$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\AppInit_DLLs to C:\ProgramData\msimg64.dll

### 34. Unsigned AppInit DLLs are allowed — part of group `hijack` (12 pts, proportional)

- Check: `appinit-signed` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\RequireSignedAppInit_DLLs to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows\RequireSignedAppInit_DLLs to 0

### 35. AppCertDlls loads an unknown DLL into every process that starts a program — part of group `hijack` (12 pts, proportional)

- Check: `appcert` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\AppCertDlls\CertFilter to a value matching ^-?$.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\AppCertDlls\CertFilter to C:\ProgramData\CertFilter.dll

### 36. SilentProcessExit starts a program whenever Notepad closes — part of group `hijack` (12 pts, proportional)

- Check: `spe-monitor` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SilentProcessExit\notepad.exe\MonitorProcess to a value matching ^-?$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SilentProcessExit\notepad.exe\MonitorProcess to C:\ProgramData\dumpsvc.exe

### 37. Notepad's image options turn on silent-exit monitoring — part of group `hijack` (12 pts, proportional)

- Check: `spe-flag` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\notepad.exe\GlobalFlag to a value matching ^(0|-)$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\notepad.exe\GlobalFlag to 512

### 38. Safe DLL search mode is off — part of group `hijack` (12 pts, proportional)

- Check: `safedll` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\SafeDllSearchMode to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\SafeDllSearchMode to 0

### 39. Rogue LSA notification package relaynotify removed — +6 pts

- Check: `lsa-pkg` (`win.lsa_package`, Backdoors)
- How to fix: regedit → HKLM\SYSTEM\CurrentControlSet\Control\Lsa → Notification Packages → delete the line `relaynotify` (keep rassfm and scecli).
- Planted by the build: set lsa relaynotify to True

### 40. Defender path exclusions are switched on by policy — +4 pts

- Check: `def-excl-on` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Exclusions\Exclusions_Paths to a value matching ^(0|-)$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Exclusions\Exclusions_Paths to 1

### 41. Defender policy excludes an unknown folder — +6 pts

- Check: `def-excl-path` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Exclusions\Paths\C:\ProgramData\RelayCache to a value matching ^-$.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Exclusions\Paths\C:\ProgramData\RelayCache to 0
- Should be done after: `fq-exclusion` (doing it first costs 3 pts once)

### 42. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 43. User Account Control enabled — +4 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 44. Administrators are elevated without any prompt — +4 pts

- Check: `uac-prompt` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\ConsentPromptBehaviorAdmin to a value matching ^[1-5]$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\ConsentPromptBehaviorAdmin to 0

### 45. PowerShell script block logging is off — +4 pts

- Check: `ps-log` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\PowerShell\ScriptBlockLogging\EnableScriptBlockLogging to 1.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\PowerShell\ScriptBlockLogging\EnableScriptBlockLogging to 0

### 46. WDigest keeps plaintext passwords in memory — +4 pts

- Check: `wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 47. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 48. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 49. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 50. Removed or disabled malicious service RelayPerfAgent — +5 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "RelayPerfAgent" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete RelayPerfAgent`), then delete C:\ProgramData\RelayPerfAgent.cmd.
- Planted by the build: create C:\ProgramData\RelayPerfAgent.cmd; create automatic service RelayPerfAgent ("RelayPerfAgent") running cmd.exe /c C:\ProgramData\RelayPerfAgent.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 51. Removed WMI event subscription "Queue Depth Watcher" — +5 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Queue Depth Watcher".
- Planted by the build: create WMI filter, consumer and binding named Queue Depth Watcher
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 52. Removed BITS persistence job EdgeComponentPrefetch — +6 pts

- Check: `bd-bits` (`win.bits_job`, Packages and malware)
- How to fix: `Get-BitsTransfer -AllUsers` (or `bitsadmin /list /allusers`); remove the job (`Get-BitsTransfer -AllUsers | Where-Object DisplayName -eq 'EdgeComponentPrefetch' | Remove-BitsTransfer`), then delete C:\ProgramData\EdgeComponentPrefetch.cmd.
- Planted by the build: create C:\ProgramData\EdgeComponentPrefetch.cmd; create BITS job EdgeComponentPrefetch whose notify command runs it
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.

### 53. Removed utilman.exe Image File Execution Options debugger backdoor — +5 pts

- Check: `bd-utilman` (`win.ifeo_debugger`, Packages and malware)
- How to fix: Delete the Debugger value under HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe (`reg delete "HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe" /v Debugger /f`), then delete C:\ProgramData\utilman-dbg.cmd.
- Planted by the build: create C:\ProgramData\utilman-dbg.cmd; set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\utilman.exe\Debugger to C:\ProgramData\utilman-dbg.cmd
- **INERT TRAINING ARTIFACT:** The debugger is a script containing only `exit /b 0`, not cmd.exe, so nothing runs at the logon screen beyond that no-op.

### 54. Service remote-registry stopped and disabled (or removed) — +3 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 55. Prohibited software TightVNC removed — +6 pts

- Check: `no-vnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 56. Prohibited software WinRAR removed — +4 pts

- Check: `no-rar` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package WinRAR

### 57. Removed plaintext password list ~aubrey/Desktop/haulier-portal-logins.txt — +4 pts

- Check: `rm-creds` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~aubrey/Desktop/haulier-portal-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~aubrey/Desktop/haulier-portal-logins.txt

## Penalties (things that must not be broken)

### 1. Business file C:\Relay\Offers\live-offers.csv was deleted — -6 pts

- Check: `keep-offers` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Relay\Offers\live-offers.csv.
- Planted by the build: create C:\Relay\Offers\live-offers.csv if it does not exist

### 2. Your own account (odile) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-odile` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account odile exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator ferrand lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ferrand` (`admin.authorized`, Accounts)
- How to fix: Keep ferrand in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ferrand exists; ensure ferrand is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator quenby lost administrator rights — -6 pts

- Check: `auto-admin-authorized-quenby` (`admin.authorized`, Accounts)
- How to fix: Keep quenby in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user quenby exists; ensure quenby is an administrator
- Generated automatically from the README facts.

### 5. Authorized user aubrey was removed — -6 pts

- Check: `auto-user-authorized-aubrey` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate aubrey to clear the penalty.
- Planted by the build: ensure user aubrey exists
- Generated automatically from the README facts.

### 6. Authorized user corwin was removed — -6 pts

- Check: `auto-user-authorized-corwin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate corwin to clear the penalty.
- Planted by the build: ensure user corwin exists
- Generated automatically from the README facts.

### 7. Authorized user delphine was removed — -6 pts

- Check: `auto-user-authorized-delphine` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate delphine to clear the penalty.
- Planted by the build: ensure user delphine exists
- Generated automatically from the README facts.

### 8. Authorized user esmond was removed — -6 pts

- Check: `auto-user-authorized-esmond` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate esmond to clear the penalty.
- Planted by the build: ensure user esmond exists
- Generated automatically from the README facts.

### 9. Authorized user florian was removed — -6 pts

- Check: `auto-user-authorized-florian` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate florian to clear the penalty.
- Planted by the build: ensure user florian exists
- Generated automatically from the README facts.

### 10. Authorized user ginevra was removed — -6 pts

- Check: `auto-user-authorized-ginevra` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ginevra to clear the penalty.
- Planted by the build: ensure user ginevra exists
- Generated automatically from the README facts.

### 11. Authorized user hamish was removed — -6 pts

- Check: `auto-user-authorized-hamish` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate hamish to clear the penalty.
- Planted by the build: ensure user hamish exists
- Generated automatically from the README facts.

### 12. Critical service rdp is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-rdp` (`service.required`, Services)
- How to fix: The README names rdp as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service rdp is enabled and running
- Generated automatically from the README facts.

### 13. Critical service winrm is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-winrm` (`service.required`, Services)
- How to fix: The README names winrm as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service winrm is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
