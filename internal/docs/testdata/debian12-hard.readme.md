# Northgate Mutual Branch Server — README

**Northgate Mutual Savings · Debian 12 practice image**

## Before you start

- There are 2 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as sorrel. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

The Elm Street branch of Northgate Mutual Savings runs on this Debian server. Tellers open shared documents from it all day and the queue display reads from its database. An internal audit rated the server "unacceptable" and head office wants it fixed before the examiners arrive, with no interruption to the branch.

Departments share documents through Samba file shares hosted here; file sharing must keep working. The order database (MariaDB) lives on this machine and must stay available to the application. This machine also forwards traffic between two office networks, so it must continue to route packets. Do not change the time zone of this machine; other systems depend on it staying as it is. Employees need rsync to do their jobs; this software must stay installed. Management has also asked for the following: Create a group called "auditors" and add maeve and ottoline to it. A new employee has joined: create an administrator account named "thaddeus" with a strong password.

Company policy is to use UFW (Uncomplicated Firewall) as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- sorrel (you)
- gideon — password: `Vault=Linden204`

## Authorized users

- maeve
- ottoline
- casimir
- bram

---
Bluefire practice image. Not affiliated with any competition.
