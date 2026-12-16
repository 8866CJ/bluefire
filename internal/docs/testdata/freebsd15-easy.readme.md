# Halyard Marine Supply Parts Desk — README

**Halyard Marine Supply · FreeBSD 15 practice image**

## Before you start

- There is 1 Forensics Question file on your desktop. Answer it first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wren. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Halyard Marine Supply keeps its parts catalogue and order desk on this FreeBSD workstation by the loading bay. A summer contractor had the run of it for a few months and nobody has checked it since. The owner wants it brought back in line with the shop's security policy before the busy season starts.

Administrators manage this machine remotely, so the OpenSSH server must remain installed and reachable.

Company policy is to use pf (the OpenBSD packet filter) as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- wren (you)
- corin — password: `Keel&Lantern58`

## Authorized users

- dagny
- ferris
- ottilie

## Critical services

- OpenSSH server (sshd)

## Authorized security tools

- nmap

---
Bluefire practice image. Not affiliated with any competition.
