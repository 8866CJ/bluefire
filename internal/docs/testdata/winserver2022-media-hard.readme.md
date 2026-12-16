# Marrowfield Community Radio Web Server — README

**Marrowfield Community Radio · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as linnet. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Marrowfield Community Radio is a volunteer-run station. Its website, which carries the programme schedule, show archives and the live-stream player, is hosted in IIS on this Windows Server. The station manager and the volunteer engineer manage the server with Remote Desktop.

A volunteer who left on bad terms still had a login, and the week after he left, the homepage was replaced for an hour with someone else's playlist. Nobody knows what else he touched. Secure the server without taking the website offline: the show archives are served straight from the web root, so every audio and video file under C:\inetpub\wwwroot is part of the station's output and must stay.

The engineer previews show recordings in VLC media player, which the station needs, and uses Google Chrome to test the player page; both must stay installed. Anything else that is not needed to run a radio website, such as games, file-sharing clients and personal music or video in people's folders, should go.

Please also create an account for the new volunteer, Fenwick, and put Isolde, Corvin and Mabyn in a group called Presenters.

The intranet site is hosted in IIS on this machine and must stay online. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\inetpub\wwwroot is business data, including any audio and video files, and must not be deleted. Employees need VLC and Google Chrome to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "Presenters" and add isolde, corvin and mabyn to it. A new employee has joined: create a standard account named "fenwick" with a strong password.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- linnet (you)
- ambrose — password: `Airwave#Heron66`
- tamsin — password: `Studio!Reed38`

## Authorized users

- isolde
- corvin
- mabyn
- quillon
- jessamy

---
Bluefire practice image. Not affiliated with any competition.
