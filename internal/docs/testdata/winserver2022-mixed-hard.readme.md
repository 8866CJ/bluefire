# Linden Falls Municipal Services Server — README

**Linden Falls Municipal Services · Windows Server 2022 practice image**

## Before you start

- There are 6 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as thistle. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

The town of Linden Falls runs its permit and licensing portal, its departmental document shares and its remote administration from this one Windows Server. The permit portal is a website hosted in IIS; every town department opens its folders from the "Departments" file share (C:\Departments) over the office network; and the two IT administrators manage the server with Remote Desktop. All three must keep working.

Last month a seasonal contractor, who had administrator rights on the server for the summer, was let go. Since then the portal has shown the wrong office hours twice, a department head reported that a folder she did not share was visible on the network, and the server's fan has not stopped spinning. The town clerk wants everything the contractor touched found and removed, but the portal and the Departments share cannot go down: permit applications are due this week.

The clerk's office opens documents in Google Chrome, and the IT team unpacks permit archives with 7-Zip, which must be kept up to date. The town has not approved remote-control, torrent or network-scanning software on this server.

The intranet site is hosted in IIS on this machine and must stay online. Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\inetpub\wwwroot is business data, including any audio and video files, and must not be deleted. Everything under C:\Departments is business data, including any audio and video files, and must not be deleted. Employees need Chrome to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "PermitClerks" and add aldous, brigid and fenella to it. A new employee has joined: create a standard account named "hartley" with a strong password. Make sure fenella has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- thistle (you)
- wynne — password: `Charter#Alder92`
- osmund — password: `Permit!Cedar35`

## Authorized users

- aldous
- brigid
- cormac
- delia
- ewan
- fenella

---
Bluefire practice image. Not affiliated with any competition.
