# Tidewater Logistics Dispatch Desk — README

**Tidewater Logistics Co-op · Linux Mint 21.3 practice image**

## Before you start

- There is 1 Forensics Question file on your desktop. Answer it first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as marlow. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Dispatchers at Tidewater Logistics Co-op plan the day's routes on this Linux Mint workstation. The night-shift supervisor connects to it from the depot, and the co-op's insurer now requires proof that it is locked down. The previous technician left in a hurry and nobody has reviewed the machine since.

Administrators manage this machine remotely, so the OpenSSH server must remain installed and reachable. Do not change the display manager of this machine; other systems depend on it staying as it is. Employees need firefox to do their jobs; this software must stay installed.

Company policy is to use UFW (Uncomplicated Firewall) as the host firewall on this machine. Do not replace it with a different firewall.

## Tasks from management

1. Make sure anselm has to choose a new password the next time they log in.

## Authorized administrators

- marlow (you)
- odalys — password: `Copper&Sail19`

## Authorized users

- jericho
- pilar
- anselm
- yusra

## Critical services

- OpenSSH server (sshd)

---
Bluefire practice image. Not affiliated with any competition.
