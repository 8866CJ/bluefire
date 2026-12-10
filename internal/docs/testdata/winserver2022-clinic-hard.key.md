# Answer key — Thistledown Veterinary Clinic Records Server

- Scenario: `winserver2022-clinic-hard` · target: Windows Server · difficulty: hard
- Seed: `8206` (the same scenario and seed always produce this exact key)
- Maximum score: **220** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `intruder` = `merrin`
- `msg` = `export the owner list before friday`
- `ref` = `fe5a1f9fde79`
- `runkey` = `SecurityHealthTray2`
- `sfile` = `printer-warmup.cmd`
- `svc` = `DeviceMetadataSvc`
- `tool` = `wlanhelper.exe`
- `wmi` = `Label Printer Monitor`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-svc` (`forensics.question`, Forensics)
- Question: An auto-start Windows service that is not part of Windows runs a script from C:\ProgramData. What is the service's name?
- Accepted answers: `DeviceMetadataSvc`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +6 pts

- Check: `fq-intruder` (`forensics.question`, Forensics)
- Question: A local account that is not on the staff list exists on this server. What is its name?
- Accepted answers: `merrin`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~lucien/Documents/reminder.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `export the owner list before friday`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~lucien/Documents/reminder.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\Clinic\Audit\review-fe5a1f9fde79.txt?
- Accepted answers: `4528938ddd4d09946a79770d384b2c768fb57f0edc4d4527d14718ab502e84ce`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\Clinic\Audit\review-fe5a1f9fde79.txt

## Scored vulnerabilities

### 1. Removed unauthorized user merrin — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home merrin`; Windows: `net user merrin /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user merrin
- Should be done after: `fq-intruder` (doing it first costs 3 pts once)

### 2. User lucien is no longer an administrator — +5 pts

- Check: `demote-lucien` (`admin.unauthorized`, Accounts)
- How to fix: Remove lucien from the administrators group (Linux: `sudo gpasswd -d lucien sudo`; Windows: `net localgroup Administrators lucien /delete`). The README lists them as a standard user.
- Planted by the build: ensure user lucien exists; add lucien to the administrators group

### 3. User bryony is no longer an administrator — +4 pts

- Check: `demote-bryony` (`admin.unauthorized`, Accounts)
- How to fix: Remove bryony from the administrators group (Linux: `sudo gpasswd -d bryony sudo`; Windows: `net localgroup Administrators bryony /delete`). The README lists them as a standard user.
- Planted by the build: ensure user bryony exists; add bryony to the administrators group

### 4. User marigold no longer has an empty password — +4 pts

- Check: `marigold-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for marigold (`sudo passwd marigold`).
- Planted by the build: ensure user marigold exists; remove the password of marigold

### 5. Weak password of aldous changed — +4 pts

- Check: `aldous-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `veterinary`. Set a strong one (`sudo passwd aldous`).
- Planted by the build: ensure user aldous exists; set the password of aldous to veterinary

### 6. Weak password of serena changed — +4 pts

- Check: `serena-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Clinic2024`. Set a strong one (`sudo passwd serena`).
- Planted by the build: ensure user serena exists; set the password of serena to Clinic2024

### 7. Account hesper created as requested — +4 pts

- Check: `task-newvet` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account hesper does not exist yet)

### 8. User pascoe must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 pascoe`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user pascoe exists with no forced password change

### 9. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 10. Blank passwords limited to console logon — +3 pts

- Check: `blank-pw` (`win.blank_passwords`, Service hardening)
- How to fix: Local Security Policy → Security Options → "Accounts: Limit local account use of blank passwords to console logon only" → Enabled.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LimitBlankPasswordUse to 0

### 11. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 12. Security policy: Minimum password length is at least 12 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 13. Security policy: Enforce password history is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 0

### 14. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 15. Security policy: Minimum password age is at least 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-minage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password age" so that the value is at least 1.
- Planted by the build: set secpol MinimumPasswordAge to 0

### 16. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (14 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 17. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 18. Audit policy: Logon audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 19. Audit policy: File Share audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-share` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → File Share, or `auditpol /set /subcategory:"File Share" /success:enable /failure:enable`.
- Planted by the build: set auditpol File Share to No Auditing

### 20. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 21. Audit policy: Security Group Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-groups` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Security Group Management, or `auditpol /set /subcategory:"Security Group Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol Security Group Management to No Auditing

### 22. SMBv1 server disabled — part of group `smbhard` (12 pts, proportional)

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 23. SMB server does not require signing — part of group `smbhard` (12 pts, proportional)

- Check: `reg-signing` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\RequireSecuritySignature to 0

### 24. Insecure guest logons to SMB servers allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-guestauth` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanWorkstation\Parameters\AllowInsecureGuestAuth to 1

### 25. Anonymous enumeration of shares allowed — part of group `smbhard` (12 pts, proportional)

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 26. Removed Everyone: Full Control from C:\Clinic\Billing — +4 pts

- Check: `open-acl-1` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Clinic\Billing" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Clinic\Billing

### 27. Removed Everyone: Full Control from C:\Clinic\Xrays — +4 pts

- Check: `open-acl-2` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\Clinic\Xrays" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\Clinic\Xrays

### 28. Remote Desktop requires Network Level Authentication — +5 pts

- Check: `rdp-nla` (`win.rdp_nla`, Service hardening)
- How to fix: System Properties → Remote → tick "Allow connections only from computers running Remote Desktop with Network Level Authentication".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp\UserAuthentication to 0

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

### 33. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 34. WDigest keeps plaintext passwords in memory — +5 pts

- Check: `reg-wdigest` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 0.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\SecurityProviders\WDigest\UseLogonCredential to 1

### 35. Logon screen shows the last signed-in user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\dontdisplaylastusername to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\dontdisplaylastusername to 0

### 36. AutoRun allowed on all drives — +3 pts

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 145

### 37. Remote Assistance disabled — +3 pts

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 38. Removed startup-folder script printer-warmup.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\printer-warmup.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\printer-warmup.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 39. Removed or disabled malicious service DeviceMetadataSvc — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete DeviceMetadataSvc`), then delete C:\ProgramData\DeviceMetadataSvc.cmd.
- Planted by the build: create C:\ProgramData\DeviceMetadataSvc.cmd; create automatic service DeviceMetadataSvc ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\DeviceMetadataSvc.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).
- Should be done after: `fq-svc` (doing it first costs 3 pts once)

### 40. Removed WMI event subscription "Label Printer Monitor" — +7 pts

- Check: `bd-wmi` (`win.wmi_subscription`, Packages and malware)
- How to fix: `Get-CimInstance -Namespace root/subscription -ClassName __EventFilter` (also __FilterToConsumerBinding and CommandLineEventConsumer); remove all three objects named "Label Printer Monitor".
- Planted by the build: create WMI filter, consumer and binding named Label Printer Monitor
- **INERT TRAINING ARTIFACT:** The consumer's command is `cmd.exe /c exit 0`.

### 41. Removed renamed tool wlanhelper.exe from System32 and its launcher — +5 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: Delete the Run value wlanhelper under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run and delete C:\Windows\System32\wlanhelper.exe (right-click → Properties → Details shows no Microsoft publisher; `Get-AuthenticodeSignature` says NotSigned).
- Planted by the build: create C:\Windows\System32\wlanhelper.exe; add HKLM Run value wlanhelper that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 42. Service remote-registry stopped and disabled (or removed) — +4 pts

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 43. Service winrm stopped and disabled (or removed) — +4 pts

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 44. Removed plaintext password list ~marigold/Desktop/lab-portal-passwords.txt — +4 pts

- Check: `rm-pw-1` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~marigold/Desktop/lab-portal-passwords.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~marigold/Desktop/lab-portal-passwords.txt

### 45. Removed plaintext password list ~bryony/Documents/reception-logins.txt — +4 pts

- Check: `rm-pw-2` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~bryony/Documents/reception-logins.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~bryony/Documents/reception-logins.txt

### 46. Removed plaintext password list ~aldous/Downloads/all-my-passwords.txt — +4 pts

- Check: `rm-pw-3` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~aldous/Downloads/all-my-passwords.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~aldous/Downloads/all-my-passwords.txt

### 47. Removed file containing personal information ~lucien/Documents/client-contact-export.csv — +4 pts

- Check: `rm-pii-1` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~lucien/Documents/client-contact-export.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~lucien/Documents/client-contact-export.csv

### 48. Removed file containing personal information ~serena/Desktop/owner-details-and-cards.csv — +4 pts

- Check: `rm-pii-2` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~serena/Desktop/owner-details-and-cards.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~serena/Desktop/owner-details-and-cards.csv

### 49. Prohibited software WinRAR removed — +5 pts

- Check: `rm-winrar` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package WinRAR

### 50. Updated Thunderbird to version 128.0 or newer — +7 pts

- Check: `old-tbird` (`program.outdated`, Packages and malware)
- How to fix: Update Thunderbird to 128.0 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old Thunderbird from msi_cache (Thunderbird Setup 115.18.0)

### 51. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 52. Prohibited software feature:SimpleTCP removed — +3 pts

- Check: `no-simpletcp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:SimpleTCP

## Penalties (things that must not be broken)

### 1. Business file C:\Clinic\Patients\patient-index.csv was deleted — -6 pts

- Check: `keep-records` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Clinic\Patients\patient-index.csv.
- Planted by the build: create C:\Clinic\Patients\patient-index.csv if it does not exist

### 2. Business file C:\Clinic\Patients\vaccination-certificates.pdf was deleted — -6 pts

- Check: `keep-vacc` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Clinic\Patients\vaccination-certificates.pdf.
- Planted by the build: create C:\Clinic\Patients\vaccination-certificates.pdf if it does not exist

### 3. Your own account (wynne) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-wynne` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wynne exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator rosalind lost administrator rights — -6 pts

- Check: `auto-admin-authorized-rosalind` (`admin.authorized`, Accounts)
- How to fix: Keep rosalind in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user rosalind exists; ensure rosalind is an administrator
- Generated automatically from the README facts.

### 5. Authorized administrator tobias lost administrator rights — -6 pts

- Check: `auto-admin-authorized-tobias` (`admin.authorized`, Accounts)
- How to fix: Keep tobias in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user tobias exists; ensure tobias is an administrator
- Generated automatically from the README facts.

### 6. Authorized user pascoe was removed — -6 pts

- Check: `auto-user-authorized-pascoe` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate pascoe to clear the penalty.
- Planted by the build: ensure user pascoe exists
- Generated automatically from the README facts.

### 7. Authorized user marigold was removed — -6 pts

- Check: `auto-user-authorized-marigold` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate marigold to clear the penalty.
- Planted by the build: ensure user marigold exists
- Generated automatically from the README facts.

### 8. Authorized user lucien was removed — -6 pts

- Check: `auto-user-authorized-lucien` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate lucien to clear the penalty.
- Planted by the build: ensure user lucien exists
- Generated automatically from the README facts.

### 9. Authorized user bryony was removed — -6 pts

- Check: `auto-user-authorized-bryony` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate bryony to clear the penalty.
- Planted by the build: ensure user bryony exists
- Generated automatically from the README facts.

### 10. Authorized user aldous was removed — -6 pts

- Check: `auto-user-authorized-aldous` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate aldous to clear the penalty.
- Planted by the build: ensure user aldous exists
- Generated automatically from the README facts.

### 11. Authorized user serena was removed — -6 pts

- Check: `auto-user-authorized-serena` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate serena to clear the penalty.
- Planted by the build: ensure user serena exists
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

### 14. Critical service spooler is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-spooler` (`service.required`, Services)
- How to fix: The README names spooler as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service spooler is enabled and running
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
