# Quillfeather Press Download Server — README

**Quillfeather Press · Linux Mint 22 practice image**

## Before you start

- There are 3 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as finch. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Quillfeather Press, a small publisher, lets bookshops download catalogues and cover art from this Linux Mint machine. Last month a bookshop reported that the download area contained files nobody at the press had put there. The owner has asked you to find out what was done to the machine and to secure it. Nobody at the press needs to log in to it remotely.

Partners still exchange files with us over FTP; the FTP server (vsftpd) must remain operational. Everything under /srv/ftp is business data, including any audio and video files, and must not be deleted. Bookshops download without accounts, so anonymous FTP access must keep working. The download area lives in /srv/ftp and must stay there. Management has also asked for the following: Install tree: the production team's packaging script calls it.

Company policy is to use UFW (Uncomplicated Firewall) as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- finch (you)
- rosalind — password: `Ember-Folio#31`

## Authorized users

- cormac
- tamsin
- idris

---
Bluefire practice image. Not affiliated with any competition.
