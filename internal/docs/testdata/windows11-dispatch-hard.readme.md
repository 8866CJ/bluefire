# Redfern Cabs Dispatch Desk — README

**Redfern Cabs · Windows 11 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wickham. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Redfern Cabs takes every booking on a single Windows 11 PC at the dispatch desk. Dispatchers log in there in shifts, keep the day's booking sheets in C:\Dispatch, and replay recorded customer calls in VLC media player when a fare is disputed; VLC is needed and must stay installed.

Nobody ever connects to the dispatch PC from elsewhere: drivers phone in and the desk is staffed round the clock, so Remote Desktop must be turned off. Last month a customer complained that a driver was sent to the wrong address, and the IT contractor found the PC had been reached from outside the depot. A remote-control tool and a network scanner turned up on it; the company never approved either, and the company has no use for a packet analyser here either.

Dispatchers look up addresses in Firefox, which must be kept up to date. Clean the PC and lock it down without interrupting the bookings.

Everything under C:\Dispatch is business data, including any audio and video files, and must not be deleted. Employees need VLC to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "Dispatchers" and add agnes, cosima and elva to it. A new employee has joined: create a standard account named "fabrice" with a strong password. Make sure agnes has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- wickham (you)
- ludovic — password: `Dispatch#Fern61`

## Authorized users

- agnes
- burl
- cosima
- dermot
- elva

---
Bluefire practice image. Not affiliated with any competition.
