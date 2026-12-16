# Harrowgate Transit Authority Web Server — README

**Harrowgate Transit Authority · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as bramble. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Harrowgate Transit Authority publishes its bus timetables and service alerts on a public website hosted in IIS on this Windows Server. The scheduling contractor uploads new timetables over FTP using a named account; nobody else should be able to reach the FTP site. The two administrators look after the server over Remote Desktop.

On Monday a fake service alert appeared on the website telling riders that all routes were suspended. The site was put right by hand, but nobody knows how the attacker got in or what else they changed. Find out, and secure the server without taking the public site offline.

The administrators use 7-Zip to unpack timetable uploads, so it must be kept up to date.

The intranet site is hosted in IIS on this machine and must stay online. Partners still exchange files with us over FTP; the FTP service must remain operational. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\inetpub\wwwroot is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "WebPublishers" and add agathe and elspeth to it. Make sure agathe has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- bramble (you)
- idony — password: `Route#Thistle63`
- lucan — password: `Depot!Ember29`

## Authorized users

- agathe
- corwin
- elspeth
- jory

---
Bluefire practice image. Not affiliated with any competition.
