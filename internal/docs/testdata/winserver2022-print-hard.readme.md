# Marlowe District Council Print Server — README

**Marlowe District Council · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as tamsin. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Marlowe District Council runs a small regional office of about forty staff. This Windows Server shares every network printer on the floor, including the large plotter in the planning department, and holds the scanned forms that the front counter prints and files all day. The two system administrators look after it with Remote Desktop.

Last month a contractor was given temporary access to "help with the printers". Since then the print queues have stalled twice, a remote-control tool nobody remembers approving has appeared in the system tray, and the plotter was found printing at three in the morning. Find out what the contractor left behind and lock the server down. Council meetings and the planning counter run on Monday, so printing and file sharing must keep working throughout.

The administrators use PuTTY on this server to reach the network switches, so it must be kept up to date. The council has not approved CCleaner or any remote-control software other than Remote Desktop.

The spooler service is part of daily operations and must keep running. Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\CouncilForms is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "CounterStaff" and add bronwen, dilys and fenella to it. Make sure dilys has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- tamsin (you)
- brannoch — password: `Counter#Quill58`
- hester — password: `Ledger!Moss12`

## Authorized users

- alaric
- bronwen
- cadoc
- dilys
- evander
- fenella
- gethin

---
Bluefire practice image. Not affiliated with any competition.
