# Kestrel Freight Relay Server — README

**Kestrel Freight Brokerage · Windows Server 2022 practice image**

## Before you start

- There are 5 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as odile. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Kestrel Freight Brokerage matches lorries with loads for about sixty hauliers. This Windows Server runs the overnight relay that passes load offers between the booking site and the hauliers' tracking systems. The two system administrators manage it with Remote Desktop, and the monitoring vendor checks it every five minutes over Windows Remote Management (WinRM). Both must keep working. The relay does not use file sharing.

Three weeks ago an outside "performance consultant" spent two days on the server. Since then the security team has seen logons at odd hours, an antivirus that stays strangely quiet, and traffic to an address nobody recognises. The consultant was careful: nothing new shows up in the Startup folder or the usual Run keys. Work out what was changed, answer the questions on the desktop, and harden the server without breaking Remote Desktop or WinRM.

The brokerage has not approved any remote-control tool other than Remote Desktop, and file-archiving or "system cleaner" utilities are not allowed on servers.

Staff connect to this machine with Remote Desktop, which must remain available. The winrm service is part of daily operations and must keep running. Everything under C:\Relay is business data, including any audio and video files, and must not be deleted.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- odile (you)
- ferrand — password: `Haulage#Tarn42`
- quenby — password: `Pallet!Wren77`

## Authorized users

- aubrey
- corwin
- delphine
- esmond
- florian
- ginevra
- hamish

---
Bluefire practice image. Not affiliated with any competition.
