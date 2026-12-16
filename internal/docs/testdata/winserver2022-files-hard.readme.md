# Corrin & Vale Architects File Server — README

**Corrin & Vale Architects · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as rowan. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Corrin & Vale is a twelve-person architecture studio. This Windows Server holds every project folder, which the designers open over the office network all day, and it shares the large-format plotter that prints construction drawings. The office manager and the IT partner manage it with Remote Desktop.

A designer's laptop was infected through a fake drawing-viewer update and was connected to the server for a week before anyone noticed. Several project folders now have permissions nobody remembers setting. Clean the server up and lock it down; drawings for two planning submissions are due on Friday, so file sharing and printing must keep working throughout.

The partners use Firefox on the server to reach the planning portal, so it must be kept up to date. The studio also plays site-walk videos in VLC media player, which it needs.

Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. The spooler service is part of daily operations and must keep running. Everything under C:\Projects is business data, including any audio and video files, and must not be deleted. Employees need VLC to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "Drafters" and add delphine, ivo and solenne to it. A new employee has joined: create a standard account named "octavia" with a strong password.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- rowan (you)
- celestine — password: `Gable#Copper81`
- magnus — password: `Truss!Fern47`

## Authorized users

- anouk
- barnaby
- delphine
- ezra
- ivo
- solenne

---
Bluefire practice image. Not affiliated with any competition.
