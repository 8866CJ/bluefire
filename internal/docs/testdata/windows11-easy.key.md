# Answer key — Marigold Dental Reception PC

- Scenario: `windows11-easy` · target: Windows · difficulty: easy
- Seed: `6006` (the same scenario and seed always produce this exact key)
- Maximum score: **75** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `intruder` = `ember`
- `note` = `call the lab before noon`

## Forensics questions

### 1. Forensics Question 1 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~/Documents/note-for-monday.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `call the lab before noon`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 1.txt to the desktop; create ~/Documents/note-for-monday.txt

## Scored vulnerabilities

### 1. Removed unauthorized user ember — +5 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home ember`; Windows: `net user ember /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user ember

### 2. User mina is no longer an administrator — +5 pts

- Check: `demote-mina` (`admin.unauthorized`, Accounts)
- How to fix: Remove mina from the administrators group (Linux: `sudo gpasswd -d mina sudo`; Windows: `net localgroup Administrators mina /delete`). The README lists them as a standard user.
- Planted by the build: ensure user mina exists; add mina to the administrators group

### 3. Guest account disabled — +4 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 4. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 5. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 6. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 7. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 8. Security policy: Minimum password length is at least 10 — +4 pts

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 10.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 9. Security policy: Password must meet complexity requirements is 1 — +4 pts

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 10. Security policy: Account lockout threshold is a value matching ^([1-9]|10)$ — +4 pts

- Check: `lockout` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Account lockout threshold" so that the value is a value matching ^([1-9]|10)$.
- Planted by the build: set secpol LockoutBadCount to 0

### 11. Audit policy: Logon audits Success and Failure — +4 pts

- Check: `audit-logon` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Logon, or `auditpol /set /subcategory:"Logon" /success:enable /failure:enable`.
- Planted by the build: set auditpol Logon to No Auditing

### 12. Defender real-time protection on — +5 pts

- Check: `defender` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Real-time protection → On.
- Planted by the build: set defender pref:DisableRealtimeMonitoring to True

### 13. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 14. Service remote-registry stopped and disabled (or removed) — +5 pts

- Check: `no-remote-registry` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 15. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 16. Removed malicious Run key WindowsHealthSvc — +6 pts

- Check: `run-key` (`win.run_key`, Packages and malware)
- How to fix: Delete the value WindowsHealthSvc under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\WindowsHealthSvc.cmd.
- Planted by the build: create C:\ProgramData\WindowsHealthSvc.cmd; add Run value WindowsHealthSvc
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 17. Removed prohibited media file ~tobias/Music/waiting-room.mp3 — +3 pts

- Check: `rm-media` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~tobias/Music/waiting-room.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~tobias/Music/waiting-room.mp3

## Penalties (things that must not be broken)

### 1. Your own account (kestrel) was locked, demoted or removed — -5 pts

- Check: `auto-user-you-kestrel` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account kestrel exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 2. Authorized administrator orla lost administrator rights — -5 pts

- Check: `auto-admin-authorized-orla` (`admin.authorized`, Accounts)
- How to fix: Keep orla in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user orla exists; ensure orla is an administrator
- Generated automatically from the README facts.

### 3. Authorized user tobias was removed — -5 pts

- Check: `auto-user-authorized-tobias` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate tobias to clear the penalty.
- Planted by the build: ensure user tobias exists
- Generated automatically from the README facts.

### 4. Authorized user mina was removed — -5 pts

- Check: `auto-user-authorized-mina` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate mina to clear the penalty.
- Planted by the build: ensure user mina exists
- Generated automatically from the README facts.

### 5. Authorized user pavel was removed — -5 pts

- Check: `auto-user-authorized-pavel` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate pavel to clear the penalty.
- Planted by the build: ensure user pavel exists
- Generated automatically from the README facts.

### 6. Required software Mozilla Firefox was removed — -5 pts

- Check: `auto-program-required-mozilla-firefox` (`program.required`, Packages and malware)
- How to fix: The README lists Mozilla Firefox as required or authorized. Reinstall it.
- Planted by the build: install package Mozilla Firefox if missing
- Generated automatically from the README facts.

