# Larkspur Community Library Web Server — README

**Larkspur Community Library · Ubuntu 24.04 practice image**

## Before you start

- There are 2 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wren. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

The Larkspur Community Library hosts its catalogue and events pages on this Ubuntu server. A volunteer set it up years ago and several people have had administrator access since. After the county's IT office found the server answering on ports nobody could explain, the library director asked you to secure it without taking the website down.

The company's public website is served by Apache from this machine and must stay online. Administrators manage this machine remotely, so the OpenSSH server must remain installed and reachable. Everything under /srv/media is business data, including any audio and video files, and must not be deleted. Do not change the time zone of this machine; other systems depend on it staying as it is. Employees need curl to do their jobs; this software must stay installed. The security team is allowed to keep nmap on this machine for authorized testing.

Company policy is to use UFW (Uncomplicated Firewall) as the host firewall on this machine. Do not replace it with a different firewall.

## Tasks from management

1. Create a group called "cataloguers" and add dmitri and saoirse to it.
2. A new employee has joined: create a standard account named "fenwick" with a strong password.

## Authorized administrators

- wren (you)
- halloran — password: `Quartz!Meadow77`
- beatrix — password: `stormsend`

## Authorized users

- dmitri
- saoirse
- lowell
- anneke

## Critical services

- Apache web server
- OpenSSH server (sshd)

---
Bluefire practice image. Not affiliated with any competition.
