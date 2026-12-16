# Thornbury Water Board Domain Controller — README

**Thornbury Water Board · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wystan. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Thornbury Water Board looks after the reservoirs and pumping stations of a small district. This Windows Server 2022 machine is the only domain controller: every staff sign-in, the shared drives and the office DNS depend on it. The telemetry service that collects readings from the pumping stations also runs here and must keep working. Administrators work at the console; Remote Desktop is not used and should be off.

The board's insurer has reported that the domain's password hashes are for sale. An investigator found that an attacker had a foothold for weeks and used it to make sure they could become a domain administrator again whenever they liked, even after a password reset. Find what they changed, answer the questions on the desktop, and secure the domain controller without breaking sign-ins, DNS, file sharing or the telemetry service.

Staff use Google Chrome and 7-Zip on this server; both are approved and must be kept up to date. Remote-control software, file-sharing clients and "cleaner" utilities are not allowed.

The Active Directory domain is thornbury.internal. User accounts are domain accounts: manage them in Active Directory Users and Computers. This server is the organization's domain controller: Active Directory, Kerberos sign-in and the domain's DNS must keep working. This machine answers DNS queries for the office and must keep doing so. Departments rely on the file shares hosted here; file and printer sharing must keep working. Everything under C:\Telemetry is business data, including any audio and video files, and must not be deleted. Employees need Chrome to do their jobs; this software must stay installed.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- wystan (you)
- imelda — password: `Sluice#Heron64`
- barnaby — password: `Weir!Otter19`

## Authorized users

- cressida
- dorrit
- ellery
- fenella
- godric
- hesketh
- isolde
- jasper

---
Bluefire practice image. Not affiliated with any competition.
