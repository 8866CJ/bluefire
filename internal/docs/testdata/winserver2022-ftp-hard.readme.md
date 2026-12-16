# Ashgrove Fresh Produce Supplier Exchange Server — README

**Ashgrove Fresh Produce · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wren. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Ashgrove Fresh Produce buys from about thirty growers. Each grower uploads its weekly price list and delivery schedule to this Windows Server over FTP, using a named login that the purchasing team hands out; the built-in IIS FTP site is the only approved way to exchange files. The two IT administrators manage the server with Remote Desktop.

Last week a grower reported seeing another supplier's price list in their FTP folder, and the server's network link has been saturated every night. Somebody has been using the machine as their own file drop and download box. Work out what was installed and what was left behind, and secure the server without interrupting supplier uploads: price lists are due on Thursday.

Only the IIS FTP site may serve files; any other FTP server, torrent client or network-scanning tool on the server is unauthorized.

Partners still exchange files with us over FTP; the FTP service must remain operational. Staff connect to this machine with Remote Desktop, which must remain available. Everything under C:\SupplierExchange is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: Create a group called "Purchasing" and add ansel, caspian and delwyn to it. A new employee has joined: create a standard account named "ottoline" with a strong password.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- wren (you)
- osric — password: `Harvest#Basil74`
- philippa — password: `Crate!Orchard36`

## Authorized users

- ansel
- bethan
- caspian
- delwyn
- edith
- fergus

---
Bluefire practice image. Not affiliated with any competition.
