# Ashgrove County Records Server — README

**Ashgrove County Clerk's Office · Windows Server 2022 practice image**

## Before you start

- There are 2 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wren. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

The Ashgrove County Clerk's Office publishes meeting records from this Windows Server and keeps scanned deeds on its file shares. Staff manage it over Remote Desktop. After a contractor's laptop was found infected, the county asked for every system that contractor touched to be reviewed, starting with this one. The public records site must stay online.

The intranet site is hosted in IIS on this machine and must stay online. Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\Records is business data, including any audio and video files, and must not be deleted.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Tasks from management

1. Create a group called "DeedClerks" and add dmitri and saoirse to it.

## Authorized administrators

- wren (you)
- halloran — password: `Quartz!Meadow77`

## Authorized users

- dmitri
- saoirse
- lowell

## Critical services

- IIS web server (World Wide Web Publishing)
- File and printer sharing (Server service)
- Remote Desktop Services

---
Bluefire practice image. Not affiliated with any competition.
