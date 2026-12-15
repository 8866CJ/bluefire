# Bluefire Linux practice VMs on Ian's Proxmox cluster

`pvel.ps1` is the Linux side of `pve.ps1`: same API layer, token and state files, its own pool `colby-linux`.
It runs on a Linux controller (PowerShell 7, `xorriso`, `openssl`). Load it with `. ./lab/proxmox/pvel.ps1`.
pve.json on that controller: `pool colby-linux`, `memoryMB 6144`, `cores 4`, `templates { <os>: <vmid> }`.
Cluster caps (Ian's hookscript): at most 3 Linux VMs running (6 GB / 4 cores each); Linux VMs must be `ostype l26`.
Everything this side puts on colby-storage is named `bfl-*`; `bf-*` belongs to the Windows side.

## Once per OS: a template

Vendor desktop ISOs, sha256-checked, live in `~/bfl-iso/` (`$env:BFL_ISODIR`) and on colby-storage as `bfl-os-<file>`.

```powershell
New-PveLinuxTemplate debian12        # ubuntu2404, ubuntu2204, debian12, mint213, mint22
Complete-PveLinuxTemplate debian12   # waits for the power-off, checks it, makes it the template
```
`New-PveLinuxTemplate` remasters the vendor ISO with xorriso (answer file + `/bf` + a grub.cfg that boots straight into
an unattended install, UEFI): Ubuntu 24.04 autoinstall (`linux/autoinstall.yaml`), Ubuntu 22.04 / Mint Ubiquity preseed
(`linux/ubiquity.seed`, appended to the ISO's own seed), Debian 12 d-i preseed with GNOME (`linux/debian.preseed`).
The remaster (`bfl-tplinst-<os>.iso`) holds the password hash; it is deleted once the template is made. The installer
reboots into the new system; `bf-firstboot.service` (`linux/firstboot.sh`) installs qemu-guest-agent and openssh-server
(stock settings), sets autologin for `student` (a lightdm drop-in, or gdm3's `[daemon]`), installs `bf-launch.service` and
powers off. `Complete-PveLinuxTemplate` boots it once, checks it through the agent (student in sudo, launcher, autologin,
no other accounts, no `/etc/bluefire-practice-vm`), empties `/etc/machine-id` (clones would share DHCP leases otherwise)
and converts it. VM: `tplL-<os>`, l26, q35 + OVMF, 4 cores / 6 GB, 25 GB qcow2 on colby-storage, e1000e on vmbr0 tag 50.
Student password: `lab/practice-vms.json` (not in git), the same one as the Windows templates.
An install that stops on a screen has no guest agent yet: `python3 -I lab/proxmox/pve-screen.py <vmid> shot.png` saves
the console as PNG (VNC websocket with the token's VM.Console right; standard library + `cryptography`). The Ubuntu
24.04 desktop installer ignores `shutdown: reboot`, so a late-command reboots it 90 s after the install.

## Build

```powershell
New-PveLinuxPracticeVms ubuntu2404-medium, debian12-hard     # at most 3 at once
```
Linked clone of the scenario's template (from its `target:`) + tools CD `bfl-ptools-<hash>.iso` (label BFTOOLS:
`dist/linux` binaries + `linux/run.sh`) + scenario CD `bfl-scen-<name>.iso` (label BFSCEN: scenario with `you: student`,
`meta.env`, `pass.txt`; it holds the answers and is deleted after the build). At boot `bf-launch` runs `run.sh`: hostname,
apt timers stopped for this boot, `bluefire build --apply`, then it removes the launcher, its log and the journal. The
host accepts the build only when the launcher is gone and `/opt/bluefire`, README.html and the Forensics Question files
exist; then shutdown, CDs off, snapshot `practice`. `Watch-PveLinuxVm <name>`, `Remove-PveVm <name>`,
`Resume-PveLinuxPracticeVms <names>` (pick builds back up after the shell died). Offline packages: `.deb` files in
`debs/` (git-excluded) go on the tools CD and next to the scenario, for `packages: {deb_cache: ./debs}`.
`& ./lab/proxmox/watch.ps1` is the same live dashboard as the Windows side: it probes Linux guests (`bfl-*`, `tplL-*`)
with bash/python3 and Windows ones with PowerShell, so it works for either pool.

## A round

```powershell
Start-PveLinuxRound bfl-debian12-s42     # revert, boot, Start round, README + FQs, paste 1 (download, forensics report, audit)
# write config.conf blind from rounds/<dir>/readme.txt + report.txt + audit.txt (cp-config skill)
Invoke-PveLinuxRun bfl-debian12-s42 <config.conf>   # paste 2: apply, wait for the score, append results.ndjson
```
Pastes run as `student` through `sudo -A` (a one-time askpass helper) in a detached `systemd-run` unit. The scripts
come from IRIT-able/cp-linux-hardening `main`. Paste 2 forces `ENABLE_LOCKOUT="yes"` and `FORENSICS_DONE="yes"` and
runs `printf 'APPLY\n' | sudo -A env CP_ASSUME_YES=1 ./run-all.sh --apply`. Forensics questions are collected but not
answered yet. Paste 1's forensics report is the Linux counterpart of Forensics-Report.ps1: the read-only sections of
`forensics-helpers.sh` (questions, users, logins, ports, proc, history, trash, os) in `~/Desktop/Forensics-Report-*.txt`.
After the run: score, per-module `[t]` timings (from the log's time stamps), `[ERROR]` lines (`cp-errors.txt`) and misses
from the coach debug view go to results.ndjson. `Complete-PveLinuxRun <name>` re-collects a run. Memory and cores
are reset from pve.json on every revert.
