# Quillfeather Software Staging Server — README

**Quillfeather Software · Windows Server 2022 practice image**

## Before you start

- There are 5 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as sorrel. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Quillfeather Software is an eight-person shop that builds booking systems for small hotels. This Windows Server is the staging box: IIS serves the test builds that clients review, and the build scripts push new versions to the FTP site using one named deploy account. The lead developer and the contract sysadmin look after it with Remote Desktop.

Two weeks ago a client noticed a staging page leaking another client's sample data. Looking into it, the sysadmin found remote-control software nobody remembers installing and a scan tool that does not belong on a production-adjacent box. Secure the server without breaking the staging site or the deploy FTP: demos are booked for Thursday.

The developers use PuTTY to reach the build hosts and Notepad++ to edit configuration on the server; both are needed and must be kept up to date. Network scanners and unmanaged remote-access tools are not authorized. Remote Desktop is the only approved way to reach this machine.

Please create an account for the new intern, Ottoline, and put Barnaby, Cosima and Dunstan in a group called Deployers.

The intranet site is hosted in IIS on this machine and must stay online. Partners still exchange files with us over FTP; the FTP service must remain operational. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\inetpub\wwwroot is business data, including any audio and video files, and must not be deleted. Everything under C:\FtpRoot is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "Deployers" and add barnaby, cosima and dunstan to it. A new employee has joined: create a standard account named "ottoline" with a strong password.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- sorrel (you)
- leofric — password: `Commit#Maple45`
- yseult — password: `Merge!Cedar92`

## Authorized users

- barnaby
- cosima
- dunstan
- evander
- philippa

---
Bluefire practice image. Not affiliated with any competition.
