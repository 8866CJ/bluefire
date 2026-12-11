# Bluefire practice VMs on Ian's Proxmox cluster

`pve.ps1` is `lab/local/local.ps1` on the Proxmox API (PowerShell 7, plain REST + the
QEMU guest agent). Load it with `. .\lab\proxmox\pve.ps1`. Cluster: node `Focusrite`,
storage `colby-storage` (dir, 491 GB; content images, iso, import), pool `colby-pool`, `vmbr0`
tag 50. Other nodes (`blue`, `Floppy`) are not visible to this token. Pool caps (Ian's
`colby-limits` hookscript, not readable by the token; `diskLimitGB`, `coreLimit`, `ramLimitGB` in
pve.json): **500 GB declared disk** (Win 11 = 40 GB, Server = 32 GB per template and per clone),
**3 running VMs at once, 6 cores / 16 GB each** (18 cores, 48 GB). `runningLimit` in pve.json; `cores`/`memoryMB` size each VM.

## Once

1. Token (user env, set once): `PVE_HOST`, `PVE_TOKEN_ID` (`user@pve!name`),
   `PVE_TOKEN_SECRET`. `Get-PveInfo` lists nodes, storage, bridges, ISOs.
2. `lab\proxmox\pve.json`: node, storage, isoStorage, pool, net, virtioIso, templates,
   memoryMB/cores per practice VM, fullClone.
3. Templates exist already: 120 `tpl2-ws2022`, 121 `tpl2-win11`. To make new ones:
   `New-PveTemplate ws2022|win11` installs unattended from the ISOs on colby-storage with an
   answer CD (same answer file + first-logon setup as the VMware lab: `student` admin,
   `bf-launch` task; virtio guest tools = guest agent + console clipboard). Win 11 needs two
   console clicks: "I don't have a product key", then Tamper Protection off at the desktop.
   `Complete-PveTemplate <os>` (checks Tamper Protection is off) makes it the template in
   pve.json. Student password: `lab\practice-vms.json` (not in git).

## Build (4 at a time)

```powershell
New-PvePracticeVms winserver2022-files-hard, winserver2022-web-hard, winserver2022-print-hard, winserver2022-ftp-hard
```
Linked clone + tools CD (`lab/fast/run.ps1` without its power-off, `dist\windows`,
`installers\`; re-uploaded only when its hash changes) + scenario CD (holds the answers:
deleted from the storage after the build). A VM is ready only when the guest agent shows
`bf-launch` gone, `C:\Bluefire`, `README.html` and the Forensics Question files; then it
is shut down, the CDs removed and snapshot `practice` taken. `Watch-PveVm <name>`,
`Get-PveVms`, `Remove-PveVm <name>`.

## A round

```powershell
Start-PveRound bf-files-s42          # revert, boot, Start round, README + paste 1 (Forensics-Report) as student
# write the config blind from rounds\<dir>\readme.txt + report.txt (cp-config-windows skill)
Invoke-PveRun bf-files-s42 <config.psd1>   # paste 2 as student, waits for the score, appends results.ndjson
```
Pastes run as `student` (elevated) via a one-shot scheduled task, deleted right after it
starts. Misses come from the coach debug view after the run (diagnosis only).
