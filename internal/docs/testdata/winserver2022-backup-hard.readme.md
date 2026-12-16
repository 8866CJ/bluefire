# Ashgrove & Pell Solicitors Backup Server — README

**Ashgrove & Pell Solicitors · Windows Server 2022 practice image**

## Before you start

- There are 5 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as perpetua. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Ashgrove & Pell is a fourteen-person law firm. This Windows Server keeps the nightly backups of the firm's case files and serves the live matter folders to the fee earners over the office network. The managing partner and the part-time IT consultant look after it with Remote Desktop.

Last month a paralegal's account was used to copy a client's file to a personal drive. Nobody can say how much else was taken or what was left behind. Secure the server without interrupting the firm: the share named Matters (C:\Firm\Matters) must stay shared, file sharing and Remote Desktop must keep working, and nothing under C:\Firm may be deleted. The extra hidden share that exposes the archive folder to everyone must go.

Only Microsoft Edge is approved for browsing on this server. Other web browsers and registry or disk cleaners are not authorized and should be removed.

The consultant has asked for a new account for the incoming trainee, Lysander Quist, and for the three document-control staff (Tabitha, Remy and Odette) to be put in a group called DocControl. Marguerite is covering a leave of absence and must be made to choose a new password at her next logon.

Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\Firm is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "DocControl" and add tabitha, remy and odette to it. A new employee has joined: create a standard account named "lysander" with a strong password. Make sure marguerite has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- perpetua (you)
- hartley — password: `Docket#Birch72`
- ismene — password: `Brief!Larch54`

## Authorized users

- tabitha
- remy
- odette
- marguerite
- caspian
- wilhelmina

---
Bluefire practice image. Not affiliated with any competition.
