# Brightwater Animal Shelter Intake Desk — README

**Brightwater Animal Shelter · Windows 11 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as alder. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Every animal that arrives at Brightwater Animal Shelter is booked in on this Windows 11 PC at the intake desk, and its kennel card is printed on the label printer beside it. Without printing, intake stops.

The PC is only ever used at the desk; nobody needs to reach it from anywhere else. A volunteer who left on bad terms had the administrator password for months, and the shelter's donor list later turned up on a public file-sharing site. The board wants this PC cleaned up and locked down before the adoption weekend.

Staff edit the kennel-card templates in Notepad++, which must be kept up to date.

The spooler service is part of daily operations and must keep running. Everything under C:\Intake is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "Volunteers" and add perpetua and sunniva to it. A new employee has joined: create a standard account named "teodor" with a strong password.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- alder (you)
- hollis — password: `Kennel#Birch74`

## Authorized users

- ines
- perpetua
- quill
- rafferty
- sunniva

---
Bluefire practice image. Not affiliated with any competition.
