# Aldermoor Research Collective Records Server — README

**Aldermoor Research Collective · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as perrin. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Aldermoor Research Collective keeps its grant records and lab notebooks on this Windows Server. Researchers open the shared folders from their own machines all day. Nobody connects to the server with Remote Desktop: the two administrators work at its console, so Remote Desktop should stay off.

Last month an account was guessed by someone trying one common password against every user. The collective believes the attacker then came back with administrator rights, left tools behind, and arranged to keep learning passwords as people changed them. Find out what happened, remove what was left behind, and harden the server without interrupting file sharing.

Staff use Google Chrome, 7-Zip and Notepad++ on this server; all three are approved and must be kept up to date. The collective does not allow remote-control software, file-sharing clients, system "cleaners", network scanners, games or personal media on its servers. Windows must install updates automatically.

Departments rely on the file shares hosted here; file and printer sharing must keep working. Everything under C:\Records is business data, including any audio and video files, and must not be deleted. Employees need Chrome to do their jobs; this software must stay installed.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- perrin (you)
- isolde — password: `Quartz#Meadow58`
- thaddeus — password: `Lumen!Harbor26`

## Authorized users

- birgit
- caspian
- eluned
- florian
- greta
- hollis
- odette

---
Bluefire practice image. Not affiliated with any competition.
