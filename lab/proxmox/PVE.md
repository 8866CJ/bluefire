# Bluefire practice VMs on Ian's Proxmox cluster

`pve.ps1` is `lab/local/local.ps1` on the Proxmox API (PowerShell 7, plain REST + the
QEMU guest agent). Load it with `. .\lab\proxmox\pve.ps1`. Cluster: node `Focusrite`,
storage `colby-storage`, pool `colby-pool`, `vmbr0` tag 50. Limit: 300 GB *declared*
disk in total (Win 11 = 40 GB, Server = 32 GB per template and per clone).

## Once

1. Token (user env, set once): `PVE_HOST`, `PVE_TOKEN_ID` (`user@pve!name`),
   `PVE_TOKEN_SECRET`. `Get-PveInfo` lists nodes, storage, bridges, ISOs.
2. `lab\proxmox\pve.json`: node, storage, isoStorage, pool, net, virtioIso, templates,
   memoryMB/cores per practice VM, fullClone.
3. `colby-storage` needs content type **Import** (Datacenter → Storage → Edit; needs a
   cluster admin: the colby token lacks Datastore.Allocate on /storage).
4. `New-PveTemplate ws2022` / `New-PveTemplate win11`: uploads the VMware template's
   `D:\BluefireVMs\tpl-<os>\disk.vmdk` (= its `base` snapshot: student, Tamper Protection
   off, bf-launch), imports it as qcow2 (SATA + e1000e, no drivers needed), boots it once
   with a prep CD that installs the virtio-win guest tools (guest agent, console
   clipboard) and powers off, makes it a template and records its id in pve.json.
   Student password: `lab\local\vms.json`.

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
