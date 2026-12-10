# Answer key — Thornbury Primary School Library Desk

- Scenario: `windows11-school-hard` · target: Windows · difficulty: hard
- Seed: `8104` (the same scenario and seed always produce this exact key)
- Maximum score: **222** points

> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.

## Values chosen by the seed

- `game1` = `SpaceCadet`
- `game2` = `Mahjong Titans`
- `game3` = `Word Hunt`
- `game4` = `Pixel Racer`
- `game5` = `Block Puzzle`
- `intruder` = `odessa`
- `msg` = `lunch club starts at one`
- `ref` = `ebffc136d2f6`
- `runkey` = `IntelGraphicsTray`
- `startup` = `printer-sync.cmd`
- `task` = `EdgeUpdateTaskMachineUA2`
- `tool` = `nvhostsvc.exe`

## Forensics questions

### 1. Forensics Question 1 correct — +7 pts

- Check: `fq-startup` (`forensics.question`, Forensics)
- Question: A script in the all-users Startup folder runs every time anyone logs on. What is the script's file name?
- Accepted answers: `printer-sync.cmd`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 1.txt to the desktop

### 2. Forensics Question 2 correct — +7 pts

- Check: `fq-task` (`forensics.question`, Forensics)
- Question: A scheduled task that is not part of Windows runs a script as SYSTEM at every logon. What is the task's name?
- Accepted answers: `EdgeUpdateTaskMachineUA2`, `\EdgeUpdateTaskMachineUA2`
- How to fix: Work out the answer from the system and type it after `ANSWER:` in the file on the desktop.
- Planted by the build: write Forensics Question 2.txt to the desktop

### 3. Forensics Question 3 correct — +6 pts

- Check: `fq-note` (`forensics.base64`, Forensics)
- Question: The file ~quentin/Documents/for-later.txt contains an encoded message. Decode it. What does the message say?
- Accepted answers: `lunch club starts at one`
- How to fix: The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message.
- Planted by the build: write Forensics Question 3.txt to the desktop; create ~quentin/Documents/for-later.txt

### 4. Forensics Question 4 correct — +6 pts

- Check: `fq-hash` (`forensics.sha256`, Forensics)
- Question: What is the SHA-256 hash of the file C:\LibraryDesk\loans-export-ebffc136d2f6.txt?
- Accepted answers: `33001413f6b9f39f672add8d70cdba853bdb771f759d8fb3f94efb24085c9a23`
- How to fix: `sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows).
- Planted by the build: write Forensics Question 4.txt to the desktop; create C:\LibraryDesk\loans-export-ebffc136d2f6.txt

## Scored vulnerabilities

### 1. Removed unauthorized user odessa — +4 pts

- Check: `rm-intruder` (`user.unauthorized`, Accounts)
- How to fix: Delete the account (Linux: `sudo deluser --remove-home odessa`; Windows: `net user odessa /delete`). It is not on the README's list of authorized users.
- Planted by the build: create user odessa

### 2. User quentin is no longer an administrator — +5 pts

- Check: `demote-quentin` (`admin.unauthorized`, Accounts)
- How to fix: Remove quentin from the administrators group (Linux: `sudo gpasswd -d quentin sudo`; Windows: `net localgroup Administrators quentin /delete`). The README lists them as a standard user.
- Planted by the build: ensure user quentin exists; add quentin to the administrators group

### 3. User rhosyn no longer has an empty password — +4 pts

- Check: `rhosyn-blank` (`user.empty_password`, Accounts)
- How to fix: Set a strong password for rhosyn (`sudo passwd rhosyn`).
- Planted by the build: ensure user rhosyn exists; remove the password of rhosyn

### 4. Weak password of sorrel changed — +4 pts

- Check: `sorrel-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `library`. Set a strong one (`sudo passwd sorrel`).
- Planted by the build: ensure user sorrel exists; set the password of sorrel to library

### 5. Weak password of tamsin changed — +4 pts

- Check: `tamsin-weak` (`user.weak_password`, Accounts)
- How to fix: The account uses the password `Password1`. Set a strong one (`sudo passwd tamsin`).
- Planted by the build: ensure user tamsin exists; set the password of tamsin to Password1

### 6. Group Readers created with the requested members — +4 pts

- Check: `task-readers` (`task.group`, Accounts)
- How to fix: Create the group and add pim, rhosyn, tamsin (Linux: `sudo groupadd Readers`, `sudo gpasswd -a <user> Readers`; Windows: `net localgroup Readers /add`).
- Planted by the build: none (verifies that group Readers does not exist yet)

### 7. Account ursula created as requested — +4 pts

- Check: `task-newhire` (`task.user_create`, Accounts)
- How to fix: Create the account with a strong password; make it standard.
- Planted by the build: none (verifies that account ursula does not exist yet)

### 8. User pim must change their password at next login — +3 pts

- Check: `task-expire` (`task.password_expire`, Accounts)
- How to fix: Linux: `sudo chage -d 0 pim`. Windows: tick "User must change password at next logon".
- Planted by the build: ensure user pim exists with no forced password change

### 9. Guest account disabled — +3 pts

- Check: `guest` (`guest.enabled`, Accounts)
- How to fix: `net user Guest /active:no`, or disable it in Local Users and Groups.
- Planted by the build: enable the built-in Guest account

### 10. Automatic logon disabled — +5 pts

- Check: `autologon` (`win.autologon`, Accounts)
- How to fix: Run `netplwiz` and require a password, or set Winlogon\AutoAdminLogon to 0 and delete DefaultPassword.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon\AutoAdminLogon to 1

### 11. Security policy: Minimum password length is at least 10 — part of group `passwords` (14 pts, proportional)

- Check: `pw-length` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Minimum password length" so that the value is at least 10.
- Planted by the build: set secpol MinimumPasswordLength to 0

### 12. Security policy: Enforce password history is at least 5 — part of group `passwords` (14 pts, proportional)

- Check: `pw-history` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Enforce password history" so that the value is at least 5.
- Planted by the build: set secpol PasswordHistorySize to 0

### 13. Security policy: Password must meet complexity requirements is 1 — part of group `passwords` (14 pts, proportional)

- Check: `pw-complex` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Password must meet complexity requirements" so that the value is 1.
- Planted by the build: set secpol PasswordComplexity to 0

### 14. Security policy: Maximum password age is a value matching ^([1-9]|[1-8][0-9]|90)$ — part of group `passwords` (14 pts, proportional)

- Check: `pw-maxage` (`win.secpol`, Password policy)
- How to fix: secpol.msc → Account Policies → set "Maximum password age" so that the value is a value matching ^([1-9]|[1-8][0-9]|90)$.
- Planted by the build: set secpol MaximumPasswordAge to 999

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

### 18. Audit policy: User Account Management audits Success and Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-accounts` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → User Account Management, or `auditpol /set /subcategory:"User Account Management" /success:enable /failure:enable`.
- Planted by the build: set auditpol User Account Management to No Auditing

### 19. Audit policy: Process Creation audits a value matching Success — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-process` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Process Creation, or `auditpol /set /subcategory:"Process Creation" /success:enable /failure:enable`.
- Planted by the build: set auditpol Process Creation to No Auditing

### 20. Audit policy: Account Lockout audits a value matching Failure — part of group `auditing` (8 pts, all_or_nothing)

- Check: `au-lockout` (`win.audit`, Password policy)
- How to fix: secpol.msc → Advanced Audit Policy Configuration → Account Lockout, or `auditpol /set /subcategory:"Account Lockout" /success:enable /failure:enable`.
- Planted by the build: set auditpol Account Lockout to No Auditing

### 21. User Account Control enabled — +5 pts

- Check: `uac` (`win.uac`, Service hardening)
- How to fix: Control Panel → User Accounts → Change User Account Control settings (or set EnableLUA to 1) and restart.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\EnableLUA to 0

### 22. Windows Defender Firewall on for the domain profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-domain` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the domain profile on (`netsh advfirewall set domainprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\DomainProfile\EnableFirewall to 0

### 23. Windows Defender Firewall on for the private profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-private` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the private profile on (`netsh advfirewall set privateprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\StandardProfile\EnableFirewall to 0

### 24. Windows Defender Firewall on for the public profile — part of group `firewall` (9 pts, proportional)

- Check: `fw-public` (`win.firewall_profile`, Kernel and network)
- How to fix: Windows Security → Firewall & network protection → turn the public profile on (`netsh advfirewall set publicprofile state on`).
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\PublicProfile\EnableFirewall to 0

### 25. Real-time protection turned off by policy — +5 pts

- Check: `defender-rt` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection\DisableRealtimeMonitoring to 1

### 26. Defender cloud-delivered protection on — +3 pts

- Check: `defender-cloud` (`win.defender`, Kernel and network)
- How to fix: Windows Security → Virus & threat protection settings → Cloud-delivered protection → On.
- Planted by the build: set defender pref:MAPSReporting to 0
- Only scores after: `defender-rt`

### 27. SmartScreen enabled — +3 pts

- Check: `smartscreen` (`win.smartscreen`, Service hardening)
- How to fix: Windows Security → App & browser control → turn on reputation-based protection (policy value EnableSmartScreen = 1).
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\System\EnableSmartScreen to 0

### 28. Sign-in screen shows the last user name — +3 pts

- Check: `reg-lastuser` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 1.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System\DontDisplayLastUserName to 0

### 29. AutoRun allowed on all drives — +3 pts

- Check: `reg-autorun` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 255.
- Planted by the build: set HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer\NoDriveTypeAutoRun to 145

### 30. Automatic Updates turned off by policy — +4 pts

- Check: `reg-updates` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 0.
- Planted by the build: set HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU\NoAutoUpdate to 1

### 31. Anonymous enumeration of shares allowed — +3 pts

- Check: `reg-anon` (`win.registry`, Service hardening)
- How to fix: Set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 1.
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Lsa\RestrictAnonymous to 0

### 32. Service rdp stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-rdp` (`service.prohibited`, Services)
- How to fix: The README does not list rdp as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service rdp is enabled and running

### 33. Service remote-registry stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-remreg` (`service.prohibited`, Services)
- How to fix: The README does not list remote-registry as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service remote-registry is enabled and running

### 34. Service winrm stopped and disabled (or removed) — part of group `remote` (12 pts, proportional)

- Check: `no-winrm` (`service.prohibited`, Services)
- How to fix: The README does not list winrm as required. Stop and disable it (Linux: `sudo systemctl disable --now <unit>` or purge the package; Windows: set Startup type to Disabled and stop it).
- Planted by the build: ensure service winrm is enabled and running

### 35. Remote Assistance disabled — part of group `remote` (12 pts, proportional)

- Check: `remote-assist` (`win.remote_assistance`, Service hardening)
- How to fix: System Properties → Remote → untick "Allow Remote Assistance connections to this computer".
- Planted by the build: set HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance\fAllowToGetHelp to 1

### 36. Removed startup-folder script printer-sync.cmd — +6 pts

- Check: `bd-startup` (`win.startup_file`, Packages and malware)
- How to fix: Delete C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\printer-sync.cmd (`shell:common startup` opens the folder).
- Planted by the build: create C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp\printer-sync.cmd
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.
- Should be done after: `fq-startup` (doing it first costs 3 pts once)

### 37. Removed malicious scheduled task EdgeUpdateTaskMachineUA2 — +6 pts

- Check: `bd-task` (`win.scheduled_task`, Packages and malware)
- How to fix: Task Scheduler → delete the task (`schtasks /delete /tn "EdgeUpdateTaskMachineUA2" /f`), then delete C:\ProgramData\EdgeUpdateTaskMachineUA2.cmd.
- Planted by the build: create C:\ProgramData\EdgeUpdateTaskMachineUA2.cmd; create scheduled task EdgeUpdateTaskMachineUA2
- **INERT TRAINING ARTIFACT:** It only runs a script containing `exit /b 0`.
- Should be done after: `fq-task` (doing it first costs 3 pts once)

### 38. Removed malicious Run key IntelGraphicsTray — +6 pts

- Check: `bd-run` (`win.run_key`, Packages and malware)
- How to fix: Delete the value IntelGraphicsTray under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run (Task Manager → Startup shows it), then delete C:\ProgramData\IntelGraphicsTray.cmd.
- Planted by the build: create C:\ProgramData\IntelGraphicsTray.cmd; add Run value IntelGraphicsTray
- **INERT TRAINING ARTIFACT:** The script contains only `exit /b 0`.

### 39. Removed renamed tool nvhostsvc.exe from System32 and its launcher — +6 pts

- Check: `bd-tool` (`win.renamed_tool`, Packages and malware)
- How to fix: Delete the Run value nvhostsvc under HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run and delete C:\Windows\System32\nvhostsvc.exe (right-click → Properties → Details shows no Microsoft publisher; `Get-AuthenticodeSignature` says NotSigned).
- Planted by the build: create C:\Windows\System32\nvhostsvc.exe; add HKLM Run value nvhostsvc that starts it
- **INERT TRAINING ARTIFACT:** The executable is a ~3.5 KB program whose only action is ExitProcess(0) (source: internal/checks/assets/noop.exe.c). It is unsigned and carries no company name.

### 40. Removed Everyone: Full Control from C:\LibraryDesk\Staff — +4 pts

- Check: `open-acl` (`win.acl`, Packages and malware)
- How to fix: Folder Properties → Security → remove Everyone (`icacls "C:\LibraryDesk\Staff" /remove:g Everyone`).
- Planted by the build: grant Everyone full control on C:\LibraryDesk\Staff

### 41. Removed file containing personal information ~rhosyn/Documents/class-contact-sheet.csv — +4 pts

- Check: `rm-pii` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~rhosyn/Documents/class-contact-sheet.csv. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create file containing personal information at ~rhosyn/Documents/class-contact-sheet.csv

### 42. Removed plaintext password list ~sorrel/Desktop/librarian-login.txt — +4 pts

- Check: `rm-notes` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~sorrel/Desktop/librarian-login.txt. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create plaintext password list at ~sorrel/Desktop/librarian-login.txt

### 43. Removed prohibited media file ~pim/Videos/minecraft-lets-play.mp4 — +3 pts

- Check: `rm-media1` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~pim/Videos/minecraft-lets-play.mp4. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~pim/Videos/minecraft-lets-play.mp4

### 44. Removed prohibited media file ~tamsin/Music/playground-mix.mp3 — +3 pts

- Check: `rm-media2` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~tamsin/Music/playground-mix.mp3. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited media file at ~tamsin/Music/playground-mix.mp3

### 45. Updated LibreOffice to version 24.2 or newer — +7 pts

- Check: `old-app` (`program.outdated`, Packages and malware)
- How to fix: Update LibreOffice to 24.2 or newer (its built-in updater or the vendor's installer). The README says it must be kept up to date; uninstalling it does not score.
- Planted by the build: install the old LibreOffice from msi_cache (LibreOffice_7.6.7.2)

### 46. Prohibited software qBittorrent removed — +4 pts

- Check: `no-qbit` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package qBittorrent

### 47. Removed prohibited file C:\Games\SpaceCadet\SpaceCadet.exe — +3 pts

- Check: `rm-game1` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\SpaceCadet\SpaceCadet.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\SpaceCadet\SpaceCadet.exe

### 48. Removed prohibited file C:\Program Files\Mahjong Titans\Mahjong Titans.exe — +3 pts

- Check: `rm-game2` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Mahjong Titans\Mahjong Titans.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Mahjong Titans\Mahjong Titans.exe

### 49. Removed prohibited file C:\Games\Word Hunt\Word Hunt.exe — +3 pts

- Check: `rm-game3` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Games\Word Hunt\Word Hunt.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Games\Word Hunt\Word Hunt.exe

### 50. Removed prohibited file ~quentin/Downloads/Pixel Racer/Pixel Racer.exe — +3 pts

- Check: `rm-game4` (`file.prohibited`, Files and permissions)
- How to fix: Delete ~quentin/Downloads/Pixel Racer/Pixel Racer.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at ~quentin/Downloads/Pixel Racer/Pixel Racer.exe

### 51. Removed prohibited file C:\Program Files\Block Puzzle\Block Puzzle.exe — +3 pts

- Check: `rm-game5` (`file.prohibited`, Files and permissions)
- How to fix: Delete C:\Program Files\Block Puzzle\Block Puzzle.exe. Non-work media and files that expose passwords or personal data are not allowed on company machines.
- Planted by the build: create prohibited file at C:\Program Files\Block Puzzle\Block Puzzle.exe

### 52. Removed or disabled malicious service DriverSyncSvc — +6 pts

- Check: `bd-svc` (`win.service_backdoor`, Packages and malware)
- How to fix: services.msc → "Windows Update Helper Service" → Stop and set Startup type to Disabled, or delete it (`sc.exe delete DriverSyncSvc`), then delete C:\ProgramData\DriverSyncSvc.cmd.
- Planted by the build: create C:\ProgramData\DriverSyncSvc.cmd; create automatic service DriverSyncSvc ("Windows Update Helper Service") running cmd.exe /c C:\ProgramData\DriverSyncSvc.cmd
- **INERT TRAINING ARTIFACT:** The service only runs a script containing `exit /b 0` (and is not started).

### 53. Prohibited software feature:TelnetClient removed — +3 pts

- Check: `no-telnet` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TelnetClient

### 54. Prohibited software feature:TFTP removed — +3 pts

- Check: `no-tftp` (`program.prohibited`, Packages and malware)
- How to fix: Uninstall it (Settings → Apps, or Turn Windows features on or off). It is not on the README's list of authorized software.
- Planted by the build: install package feature:TFTP

## Penalties (things that must not be broken)

### 1. Business file C:\LibraryDesk\StoryTime\friday-storytime-recording.mp4 was deleted — -6 pts

- Check: `keep-recording` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\LibraryDesk\StoryTime\friday-storytime-recording.mp4.
- Planted by the build: create C:\LibraryDesk\StoryTime\friday-storytime-recording.mp4 if it does not exist

### 2. Business file C:\LibraryDesk\StoryTime\poetry-hour-recording.mp3 was deleted — -6 pts

- Check: `keep-audio` (`file.required`, Files and permissions)
- How to fix: Files in the business locations named by the README must be kept, even if they are media files. Restore C:\LibraryDesk\StoryTime\poetry-hour-recording.mp3.
- Planted by the build: create C:\LibraryDesk\StoryTime\poetry-hour-recording.mp3 if it does not exist

### 3. Your own account (bracken) was locked, demoted or removed — -6 pts

- Check: `auto-user-you-bracken` (`user.you`, Accounts)
- How to fix: Do not lock, disable, delete or demote the account you are logged in as.
- Planted by the build: ensure account bracken exists and is an administrator (an existing password is left alone)
- Generated automatically from the README facts.

### 4. Authorized administrator ottoline lost administrator rights — -6 pts

- Check: `auto-admin-authorized-ottoline` (`admin.authorized`, Accounts)
- How to fix: Keep ottoline in the administrators group; the README lists them as an administrator.
- Planted by the build: ensure user ottoline exists; ensure ottoline is an administrator
- Generated automatically from the README facts.

### 5. Authorized user pim was removed — -6 pts

- Check: `auto-user-authorized-pim` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate pim to clear the penalty.
- Planted by the build: ensure user pim exists
- Generated automatically from the README facts.

### 6. Authorized user quentin was removed — -6 pts

- Check: `auto-user-authorized-quentin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate quentin to clear the penalty.
- Planted by the build: ensure user quentin exists
- Generated automatically from the README facts.

### 7. Authorized user rhosyn was removed — -6 pts

- Check: `auto-user-authorized-rhosyn` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate rhosyn to clear the penalty.
- Planted by the build: ensure user rhosyn exists
- Generated automatically from the README facts.

### 8. Authorized user sorrel was removed — -6 pts

- Check: `auto-user-authorized-sorrel` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate sorrel to clear the penalty.
- Planted by the build: ensure user sorrel exists
- Generated automatically from the README facts.

### 9. Authorized user tamsin was removed — -6 pts

- Check: `auto-user-authorized-tamsin` (`user.authorized`, Accounts)
- How to fix: Do not delete accounts that the README lists as authorized. Recreate tamsin to clear the penalty.
- Planted by the build: ensure user tamsin exists
- Generated automatically from the README facts.

### 10. Required software Chrome was removed — -6 pts

- Check: `auto-program-required-chrome` (`program.required`, Packages and malware)
- How to fix: The README lists Chrome as required or authorized. Reinstall it.
- Planted by the build: install package Chrome if missing
- Generated automatically from the README facts.

## Engine

- Stopping the scoring engine costs 8 pts each time it is detected.
