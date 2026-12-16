# Penhallow & Reeve Accountants Back-Office Server — README

**Penhallow & Reeve Accountants · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as ismay. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Penhallow & Reeve is a fourteen-person accountancy practice. This Windows Server is the back office: client folders live on its file shares, the staff open and edit client documents on it through Remote Desktop, and the partners read the shared practice mailbox from it. The practice manager and the outside IT contractor administer it.

After a phishing e-mail was opened on this server, the partners noticed that documents had been opened at night and that the mail client kept asking for a password it did not need. Clean the server and lock it down without breaking anyone's work; clients' year-end filings are due next week.

Staff edit documents in LibreOffice and read mail in Thunderbird, so both must be kept up to date. They browse the client portals with Google Chrome, which they need. Staff also unpack client archives with WinRAR, which they need and which must stay installed.

Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\ClientFiles is business data, including any audio and video files, and must not be deleted. Employees need Google Chrome and WinRAR to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "TaxTeam" and add asher, daphne and florian to it. Make sure brynn has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- ismay (you)
- leofric — password: `Ledger#Sorrel45`
- marigold — password: `Audit!Quince92`

## Authorized users

- asher
- brynn
- clement
- daphne
- emrys
- florian

---
Bluefire practice image. Not affiliated with any competition.
