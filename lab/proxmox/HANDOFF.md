# Hand-over: Bluefire practice rounds on Ian's Proxmox (state 2026-12-10, evening)

The pipeline moves to the "Autonomous ProxMox" session on Ian's desktop. This laptop starts no
more builds or rounds. Copy the whole `lab/` folder (git-excluded) to the new machine.

## What exists on the cluster
- Node `Focusrite` (other nodes `blue`, `Floppy` are not visible to the token), pool `colby-pool`,
  storage `colby-storage` (dir, 491 GB; content images, iso, import), bridge `vmbr0` tag 50.
  Pool caps (colby-limits hookscript; in pve.json): 500 GB *declared* disk, 14 cores, 56 GB RAM
  for running VMs (7 practice VMs at 2 cores / 8 GB). Declared disk (Win 11 = 40 GB, Server = 32 GB each).
- Templates (keep): **120 `tpl2-ws2022`**, **121 `tpl2-win11`**. Fresh unattended installs from
  the ISOs on colby-storage (`New-PveTemplate`): `student` admin (password in
  `lab/practice-vms.json`), virtio guest tools (QEMU guest agent, console clipboard), Tamper
  Protection off (Win 11: switched off by hand), `bf-launch` task. Old 117/118 deleted.
- ISOs on colby-storage: win11.iso, ws2022-eval.iso, virtio-win-0.1.302.iso, the current
  tools CD `bf-ptools-<hash>.iso` (1.2 GB: dist\windows + installers\).

## What works (proven end to end today)
- `pve.ps1`: API with token from env (`PVE_HOST`, `PVE_TOKEN_ID`, `PVE_TOKEN_SECRET`), retries
  network drops; linked clones + tools/scenario CDs; build verified through the guest agent
  (bf-launch gone, C:\Bluefire, README.html, Forensics files) before shutdown + `practice`
  snapshot; scenario CD deleted after the build (holds the answers).
- Rounds: `Start-PveRound` (revert, boot, POST /start, README + paste 1 as student) →
  config written blind from `rounds\<dir>\readme.txt` + `report.txt` →
  `Invoke-PveRun <name> <config>` (paste 2 as student, waits for the score, appends
  `results.ndjson`, misses from the coach debug view). `Complete-PveRun` re-collects a run.
- `watch.ps1`: live dashboard (node load, per-VM bars, build progress/ETA, round step, score).
- 4 builds in parallel take ~22 min (Server); a Server round is 10–15 min to final score.

## Results so far (all Server 2022, blind configs)
See `results.ndjson`. web s79745 212/212, files s77382 218/218, print s58135 215/223
(Point and Print + CCleaner: fixed in cp-linux-hardening d903087), office s2429 and clinic
s93675: see the last lines of results.ndjson.

## Lessons built in (don't lose these)
- tpl2's `bf-launch` startup trigger never fires by itself: `Complete-PvePracticeVm` runs the
  task through the agent when nothing is building (every 4 min).
- PS 5.1 serializes an empty pipeline as `{}` (truthy): build-probe fields are strings.
- `schtasks` prints a warning on stderr; guest scripts that call it use EAP Continue.
- Guest agent times out while CP-Run is busy: exec is retried (4×, 20 s).
- `make-iso.ps1` needs `FreeMediaBlocks = 0` (CD-size limit) and the ISO is written as
  `.part` then renamed (a killed run once uploaded a truncated ISO).
- Nmap: planted as a portable zip now (bluefire e8f5b5d); its installer's Npcap step hangs.

## Open issues / next
- **Watch Wireshark/Npcap** on netops (required) and dispatch (prohibited): same hang risk as
  Nmap. If a build sits on `Wireshark-*.exe` for 20 min, ask the scenario session to swap it.
- Scenario queue not yet played: ftp, devweb, mixed, netops, backup, media (Server);
  tax, shelter, school, design, dispatch (Win 11). backup's README names a "Matters" share
  the scenario never creates: expect a warning.
- Win 11 rounds untested on Proxmox (template 121 is ready).
- **Windows-only bits to port for a Linux box:** (1) ISO creation: `lab/make-iso.ps1` uses
  IMAPI2 via powershell.exe → use `xorriso -as mkisofs -J -R -V <LABEL>`; (2) hard-coded
  paths: `$CpRepo` (hardening repo), `$VmRoot`/`$IsoDir` from `lab/local/local.ps1`
  (D:\BluefireVMs), `dist\windows\bluefire.exe` for validate/key (use the linux build),
  `curl.exe` (already switches to `curl` off Windows), `Get-LocalState` (dot-sources local.ps1).
- Token secret was pasted in chat: regenerate it after the competition.

## In git vs. copied by hand
In git (bluefire, feat/start-gate, force-added: `lab/` stays in .git/info/exclude): `lab/proxmox/`
pve.ps1, watch.ps1, pve.json, PVE.md, this file, and what pve.ps1 needs: `lab/local/local.ps1` +
`template-setup.ps1`, `lab/make-iso.ps1`, `lab/fast/run.ps1` + `template-setup.ps1`,
`lab/autounattend.template.xml`. NOT in git (copy by hand if needed): `lab/practice-vms.json`
(student password of templates 120/121), `lab/local/vms.json`, `lab/proxmox/vms/` (coach
passphrases), `lab/proxmox/rounds/` (READMEs, reports, configs = answers), `results.ndjson`,
`coach-keys/`, `installers/`. New changes to these files need `git add -f`.
