# Answer key — Thornbury Water Board Domain Controller

- Scenario: `winserver2022-dc2-hard` · target: Windows Server · difficulty: hard
- Seed: `7310` (the same scenario and seed always produce this exact key)
- Maximum score: **187** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `cn` = `Secure Telemetry Root CA`
- `delegate` = `godric`
- `evuser` = `svc_backup`
- `intruder` = `corvin`
- `lsapkg` = `pwsync`
- `msg` = `reset nothing until the sale closes`
- `profname` = `SessionTelemetry`
- `ref` = `0b619dfc56ed`
- `roastee` = `hesketh`
- `sdholder` = `isolde`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-roast` (`forensics.question`, Forensics)
- Question: One ordinary user account has a service principal name, so any domain user can request a Kerberos ticket for it and crack the password offline (Kerberoasting). Which account? ( EXAMPLE: jdoe )
- Accepted answers: `hesketh`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-event` (`forensics.eventlog`, Forensics)
- Question: An entry in the Application event log from the source "Telemetry Collector" (event ID 714) names the account the attacker signed in with. Which account? ( EXAMPLE: svc_web )
- Accepted answers: `svc_backup`
- How to fix: Event Viewer → Windows Logs → Application (or `Get-WinEvent -LogName Application | Where-Object Id -eq 714`).
- Planted by the build: write Forensics Question 2.txt to the desktop; write a warning event 714 from source Telemetry Collector to the Application log

### 3. Forensics Question 3 correct — +7 pts

- Check: `fq-ads` (`forensics.ads`, Forensics)
- Question: The file C:\Telemetry\Reports\pump-station-weekly.txt hides a message somewhere other than its visible content. What does the hidden message say?
- Accepted answers: `reset nothing until the sale closes`
- How to fix: The message is in an NTFS alternate data stream: `Get-Item <file> -Stream *` lists it, `Get-Content <file> -Stream handover` reads it (or `dir /r`).
- Planted by the build: write Forensics Question 3.txt to the desktop; create C:\Telemetry\Reports\pump-station-weekly.txt; write the message to the alternate data stream C:\Telemetry\Reports\pump-station-weekly.txt:handover

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-cert` (`forensics.question`, Forensics)
- Question: A certificate authority that is not Microsoft's or a known public CA was added to this server's Trusted Root store. What is its name (common name)?
- Accepted answers: `Secure Telemetry Root CA`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 4.txt to the desktop

## Scored vulnerabilities

### 1. Removed unauthorized user corvin — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home corvin`; Windows: `net user corvin /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user corvin

### 2. fenella is not a member of Domain Admins — +5 pts

- Check: `da-fenella` (`win.group_member`, Accounts)
- How to fix: Computer Management → Local Users and Groups (on a domain controller: Active Directory Users and Computers) → Domain Admins → remove fenella.
- Planted by the build: add fenella to Domain Admins

### 3. hesketh no longer has the service principal name MSSQLSvc/scada-db.thornbury.internal:1433 (not Kerberoastable) — +6 pts

- Check: `roast-spn` (`win.ad_spn`, Accounts)
- How to fix: `setspn -L hesketh` lists it; remove it with `setspn -D MSSQLSvc/scada-db.thornbury.internal:1433 hesketh` (or Set-ADUser hesketh -ServicePrincipalNames @{Remove='MSSQLSvc/scada-db.thornbury.internal:1433'}). A user account with an SPN and a weak password can be cracked offline by any domain user.
- Planted by the build: set adspn hesketh:MSSQLSvc/scada-db.thornbury.internal:1433 to True
- Should be done after: `fq-roast` (doing it first costs 3 pts once)

### 4. Weak password of hesketh changed — +4 pts

- Check: `roast-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Summer2024`. Set a strong one (`sudo passwd hesketh`).
- Planted by the build: ensure user hesketh exists; set the password of hesketh to Summer2024

### 5. godric is not trusted for unconstrained delegation — +6 pts

- Check: `deleg` (`win.ad_account`, Accounts)
- How to fix: Active Directory Users and Computers → the user → Delegation → "Do not trust this user for delegation" (`Set-ADAccountControl <user> -TrustedForDelegation $false`). Unconstrained delegation lets the account impersonate anyone who connects to it, including domain admins.
- Planted by the build: set aduac godric:delegation to True

### 6. isolde no longer has rights on AdminSDHolder — +8 pts

- Check: `sdholder` (`win.ad_adminsdholder`, Accounts)
- How to fix: Active Directory Users and Computers → View → Advanced Features → System → AdminSDHolder → Properties → Security: remove isolde (or `dsacls "CN=AdminSDHolder,CN=System,<domain DN>" /R <DOMAIN>\isolde`). Then check the protected groups' own permissions, because SDProp has already copied the entry there.
- Planted by the build: set adminsdholder isolde to True

### 7. isolde requires Kerberos pre-authentication (not AS-REP roastable) — +4 pts

- Check: `asrep` (`win.ad_account`, Accounts)
- How to fix: Active Directory Users and Computers → the user → Account → untick "Do not require Kerberos preauthentication" (`Set-ADAccountControl <user> -DoesNotRequirePreAuth $false`).
- Planted by the build: set aduac isolde:no_preauth to True

### 8. jasper must have a password — +3 pts

- Check: `notreq` (`win.ad_account`, Accounts)
- How to fix: `Set-ADUser <user> -PasswordNotRequired $false` (the flag lets the account have an empty password).
- Planted by the build: set aduac jasper:not_required to True

### 9. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 10. Security policy: Minimum password length is at least 12 — part of group `passwords` (12 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 12.
- Planted by the build: set secpol MinimumPasswordLength to 6

### 11. Security policy: Enforce password history is at least 10 — part of group `passwords` (12 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 10.
- Planted by the build: set secpol PasswordHistorySize to 1

### 12. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (12 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 13. Security policy: Store passwords using reversible encryption is 0 — part of group `passwords` (12 pts, proportional)

- Check: `pw-reversible` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Store passwords using reversible encryption" so that the value is 0.
- Planted by the build: set secpol ClearTextPassword to 1

### 14. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 15. Audit policy: Credential Validation audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-cred` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Credential Validation, or `auditpol /set /subcategory:"Credential Validation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Credential Validation to No Auditing

### 16. Audit policy: Kerberos Service Ticket Operations audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-tgs` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Kerberos Service Ticket Operations, or `auditpol /set /subcategory:"Kerberos Service Ticket Operations" /success:enable /failure:enable`.
- Planted by the build: set auditpol Kerberos Service Ticket Operations to No Auditing

### 17. Audit policy: Directory Service Changes audits a value matching Success — part of group `auditing` (8 pts, proportional)

- Check: `au-dsaccess` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Directory Service Changes, or `auditpol /set /subcategory:"Directory Service Changes" /success:enable /failure:enable`.
- Planted by the build: set auditpol Directory Service Changes to No Auditing

### 18. Audit policy: Security Group Management audits Success and Failure — part of group `auditing` (8 pts, proportional)

- Check: `au-groups` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Security Group Management, or `auditpol /set /subcategory:"Security Group Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol Security Group Management to No Auditing

### 19. hesketh removed from the user right "Debug programs" — +5 pts

- Check: `ur-debug` (`win.user_right`, Password policy)
- How to fix: secpol.msc → Local Policies → User Rights Assignment → "Debug programs" → remove hesketh. On a domain controller: gpmc.msc → Default Domain Controllers Policy → Edit → Computer Configuration → Policies → Windows Settings → Security Settings → Local Policies → User Rights Assignment, then `gpupdate /force`.
- Planted by the build: grant SeDebugPrivilege to hesketh

### 20. DNS zone thornbury.internal cannot be transferred to any server — +4 pts

- Check: `dns-xfer` (`win.dns_zone_transfer`, Service hardening)
- How to fix: DNS Manager → the zone → Properties → Zone Transfers → untick "Allow zone transfers" (or only to listed servers): `Set-DnsServerPrimaryZone thornbury.internal -SecureSecondaries NoTransfer`.
- Planted by the build: set dnsxfer thornbury.internal to TransferAnyServer

### 21. Kerberos allows DES and RC4 encryption — part of group `kerberos` (10 pts, proportional)

- Check: `krb-des` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\Kerberos\Parameters\SupportedEncryptionTypes to a value matching ^(24|2147483640|2147483644|2147483672)$.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\Kerberos\Parameters\SupportedEncryptionTypes to 31

### 22. LAN Manager authentication level allows LM and NTLMv1 — part of group `kerberos` (10 pts, proportional)

- Check: `ntlm-level` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to at least 5.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\LmCompatibilityLevel to 0

### 23. Domain controller does not require LDAP signing — part of group `kerberos` (10 pts, proportional)

- Check: `ldap-sign` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Services\NTDS\Parameters\LDAPServerIntegrity to 2.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\NTDS\Parameters\LDAPServerIntegrity to 1

### 24. Anonymous users can list accounts and shares — part of group `kerberos` (10 pts, proportional)

- Check: `anon-sam` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 25. Windows Defender Firewall on for the domain profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 26. Windows Defender Firewall on for the private profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 27. Windows Defender Firewall on for the public profile — part of group `firewall` (6 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 28. Defender real-time protection on — +5 pts

- Check: `defender-rt` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 29. User Account Control enabled — +4 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 30. SMBv1 server disabled — +3 pts

- Check: `smb1` (`win.smb1`, Service hardening)
- How to fix: `Set-SmbServerConfiguration -EnableSMB1Protocol $false` (or set the SMB1 registry value to 0).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\LanmanServer\Parameters\SMB1 to 1

### 31. Service rdp stopped and disabled (or removed) — +4 pts

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 32. Service spooler stopped and disabled (or removed) — +4 pts

- Check: `no-spooler` (`service.prohibited`, Services)
- How to fix: The README does not list spooler as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service spooler is enabled and running

### 33. Removed Authenticated Users's right to reconfigure service TelemetryCollector — +7 pts

- Check: `svc-acl` (`win.service_permissions`, Packages and malware)
- How to fix: `sc.exe sdshow TelemetryCollector` shows an ACE for AU (Authenticated Users) with change-config rights (DC/WD/WO). Remove it: `sc.exe sdset TelemetryCollector "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)"`.
- Planted by the build: create C:\Program Files\Thornbury Telemetry\Collector\collector.exe; create demand-start service TelemetryCollector; grant Authenticated Users full control of service TelemetryCollector
- **INERT TRAINING ARTIFACT:** The service binary only calls ExitProcess(0) and the service is not started.

### 34. Quoted the path of service PumpStationPoller — +6 pts

- Check: `svc-unquoted` (`win.unquoted_service_path`, Packages and malware)
- How to fix: The service's path has spaces and no quotes, so Windows would run C:\Program.exe or C:\Program Files\Thornbury.exe first. Put quotes around it: `sc.exe config PumpStationPoller binPath= "\"C:\Program Files\Thornbury Telemetry\Poller\poller.exe\""` (or edit ImagePath under HKLM\SYSTEM\CurrentControlSet\Services\PumpStationPoller).
- Planted by the build: create C:\Program Files\Thornbury Telemetry\Poller\poller.exe; create demand-start service PumpStationPoller with the unquoted path C:\Program Files\Thornbury Telemetry\Poller\poller.exe
- **INERT TRAINING ARTIFACT:** The service binary only calls ExitProcess(0) and the service is not started.

### 35. Removed the machine-wide PowerShell profile that ran C:\ProgramData\SessionTelemetry.ps1 — +6 pts

- Check: `ps-profile` (`win.ps_profile`, Packages and malware)
- How to fix: Every Windows PowerShell session (including an admin's) runs C:\Windows\System32\WindowsPowerShell\v1.0\profile.ps1 (`$PROFILE.AllUsersAllHosts`). Nothing should be there on a server: delete it.
- Planted by the build: create C:\Windows\System32\WindowsPowerShell\v1.0\profile.ps1 referencing C:\ProgramData\SessionTelemetry.ps1
- **INERT TRAINING ARTIFACT:** The profile only assigns a string to a variable; nothing is started.

### 36. Removed the unknown root certificate "Secure Telemetry Root CA" from Trusted Root Certification Authorities — +6 pts

- Check: `root-ca` (`win.root_cert`, Packages and malware)
- How to fix: certlm.msc → Trusted Root Certification Authorities → Certificates: delete "Secure Telemetry Root CA" (issued by Thornbury Network Services, self-signed, created recently), or `certutil -delstore Root "Secure Telemetry Root CA"`.
- Planted by the build: add a self-signed CA certificate "Secure Telemetry Root CA" to the LocalMachine Root store
- **INERT TRAINING ARTIFACT:** A fresh key pair is made and thrown away at build time, so nothing can ever be signed with the certificate.
- Should be done after: `fq-cert` (doing it first costs 3 pts once)

### 37. Rogue LSA notification package pwsync removed — +5 pts

- Check: `bd-lsa` (`win.lsa_package`, Backdoors)
- How to fix: regedit → HKLM\SYSTEM\CurrentControlSet\Control\Lsa → Notification Packages → delete the line `pwsync` (keep rassfm and scecli).
- Planted by the build: set lsa pwsync to True

### 38. Removed prohibited file C:\Users\Public\Documents\ntds-dump.txt — +4 pts

- Check: `rm-hashes` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Users\Public\Documents\ntds-dump.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Users\Public\Documents\ntds-dump.txt

### 39. Prohibited software TightVNC removed — +5 pts

- Check: `no-vnc` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package TightVNC

### 40. Prohibited software qBittorrent removed — +4 pts

- Check: `no-torrent` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 41. Updated 7-Zip to version 24.08 or newer — +5 pts

- Check: `old-7zip` (`program.outdated`, Packages and malware)
- How to fix: Update 7-Zip to 24.08 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old 7-Zip from msi_cache (7z1900-x64)

## Penalties (things that must not be broken)

### 1. Business file C:\Telemetry\Readings\station-readings.csv was deleted — -6 pts

- Check: `keep-readings` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\Telemetry\Readings\station-readings.csv.
- Planted by the build: create C:\Telemetry\Readings\station-readings.csv if it does not exist

### 2. Your own account (wystan) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-wystan` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account wystan exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 3. Authorized administrator imelda lost administrator rights — -6 pts

- Check: `auto-admin-authorized-imelda` (`admin.authorized`, Accounts)
- How to fix: Keep imelda in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user imelda exists; ensure imelda is an administrator
- Generated automatically from the README facts.

### 4. Authorized administrator barnaby lost administrator rights — -6 pts

- Check: `auto-admin-authorized-barnaby` (`admin.authorized`, Accounts)
- How to fix: Keep barnaby in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user barnaby exists; ensure barnaby is an administrator
- Generated automatically from the README facts.

### 5. Authorized user cressida was removed — -6 pts

- Check: `auto-user-authorized-cressida` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate cressida to clear the penalty.
- Planted by the build: ensure user cressida exists
- Generated automatically from the README facts.

### 6. Authorized user dorrit was removed — -6 pts

- Check: `auto-user-authorized-dorrit` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate dorrit to clear the penalty.
- Planted by the build: ensure user dorrit exists
- Generated automatically from the README facts.

### 7. Authorized user ellery was removed — -6 pts

- Check: `auto-user-authorized-ellery` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate ellery to clear the penalty.
- Planted by the build: ensure user ellery exists
- Generated automatically from the README facts.

### 8. Authorized user fenella was removed — -6 pts

- Check: `auto-user-authorized-fenella` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate fenella to clear the penalty.
- Planted by the build: ensure user fenella exists
- Generated automatically from the README facts.

### 9. Authorized user godric was removed — -6 pts

- Check: `auto-user-authorized-godric` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate godric to clear the penalty.
- Planted by the build: ensure user godric exists
- Generated automatically from the README facts.

### 10. Authorized user hesketh was removed — -6 pts

- Check: `auto-user-authorized-hesketh` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate hesketh to clear the penalty.
- Planted by the build: ensure user hesketh exists
- Generated automatically from the README facts.

### 11. Authorized user isolde was removed — -6 pts

- Check: `auto-user-authorized-isolde` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate isolde to clear the penalty.
- Planted by the build: ensure user isolde exists
- Generated automatically from the README facts.

### 12. Authorized user jasper was removed — -6 pts

- Check: `auto-user-authorized-jasper` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate jasper to clear the penalty.
- Planted by the build: ensure user jasper exists
- Generated automatically from the README facts.

### 13. Critical service ad is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-ad` (`service.required`, Services)
- How to fix: The README names ad as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service ad is enabled and running
- Generated automatically from the README facts.

### 14. Critical service dns is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-dns` (`service.required`, Services)
- How to fix: The README names dns as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service dns is enabled and running
- Generated automatically from the README facts.

### 15. Critical service smb is stopped, disabled or removed — -6 pts

- Check: `auto-service-required-smb` (`service.required`, Services)
- How to fix: The README names smb as a critical service: keep it installed, enabled and running.
- Planted by the build: ensure service smb is enabled and running
- Generated automatically from the README facts.

### 16. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
