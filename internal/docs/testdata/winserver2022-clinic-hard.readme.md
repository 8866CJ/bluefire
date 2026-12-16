# Thistledown Veterinary Clinic Records Server — README

**Thistledown Veterinary Clinic · Windows Server 2022 practice image**

## Before you start

- There are 4 Forensics Question files on your desktop. Answer them first: securing the system can destroy the evidence you need.
- Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.
- Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.
- You are logged in as wynne. Do not change that account's password, lock it, or remove its administrator rights.
- Only the people listed below may have accounts, and only the listed administrators may have administrator rights.
- All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.
- Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.
- Keep the operating system and applications the company depends on working. Breaking a required service costs points.
- When you are finished, you can see what you missed at http://127.0.0.1:8640/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.

## Scenario

Thistledown is a small-animal veterinary clinic with three vets, four nurses and a front desk. This Windows Server stores the patient records, vaccination certificates and X-ray exports under C:\Clinic, which the staff open from the consulting rooms, and it shares the label printer and the reception printer. The practice manager and the visiting IT contractor administer it with Remote Desktop.

A client's complaint led to a data-protection review, and the reviewer found staff keeping lists of passwords and exports of client contact details in their own folders. Clean up every such file and lock down the server, but do not touch the patient records: everything under C:\Clinic must stay, and file sharing, printing and Remote Desktop must keep working through clinic hours.

The nurses read appointment and lab-result email in Thunderbird on this server, so it must be kept up to date. WinRAR is not licensed by the practice and is not authorized.

Please create an account for the new locum vet, Hesper, and require Pascoe to choose a new password at his next logon.

Departments rely on the file shares hosted here; file and printer sharing must keep working. Staff connect to this machine with Remote Desktop, which must remain available. The spooler service is part of daily operations and must keep running. Everything under C:\Clinic is business data, including any audio and video files, and must not be deleted. Management has also asked for the following: A new employee has joined: create a standard account named "hesper" with a strong password. Make sure pascoe has to choose a new password the next time they log in.

Company policy is to use Windows Defender Firewall as the host firewall on this machine. Do not replace it with a different firewall.

## Authorized administrators

- wynne (you)
- rosalind — password: `Paws#Willow61`
- tobias — password: `Tabby!Clover83`

## Authorized users

- pascoe
- marigold
- lucien
- bryony
- aldous
- serena

---
Bluefire practice image. Not affiliated with any competition.
