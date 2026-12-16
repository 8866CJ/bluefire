# Start here: taking over the Bluefire practice pipeline

Written 2026-12-16 for any AI agent or person taking over from the Claude-based setup. Read this page, then
[AGENTS.md](../AGENTS.md) (rules) and [lab/proxmox/RUNBOOK.md](../lab/proxmox/RUNBOOK.md) (how a round is run).
Nothing here is secret; do not add IPs, host names, tokens or passwords.

## What the work is

Two public repos, one loop. **bluefire** (this repo) builds scored practice images from scenarios. **cp-linux-hardening**
(the toolkit: Linux, FreeBSD and Windows hardening scripts, owner `IRIT-able`, work done on the `8866CJ` fork) is
what is being tested. Hosts build a VM from a scenario on a Proxmox cluster, write a config from the README and
forensics report alone, run the toolkit, read Bluefire's score, then fix the toolkit where it missed a check or broke
something. The goal is a toolkit that scores close to 100% on images it has never seen.

## Current state (2026-12-16)

| Item | State |
|---|---|
| bluefire `main` | engine, 29 scenarios (6 Linux/FreeBSD, 23 Windows), 121 check kinds, Windows/Linux/FreeBSD hosts, Proxmox pipeline for Windows and Linux/FreeBSD pools, builder UI, scoreboard. See [CHANGELOG.md](../CHANGELOG.md) |
| bluefire PR #8 (open) | Windows host: Defender cmdlet retries while its service restarts; BITS notify-command quote escaping. Branch `8866CJ/fix/win-build-retries` |
| bluefire branch `blind-1` (no PR) | five scenarios written for blind testing: `winserver2022-harbour-hard`, `windows11-vellum-hard`, `debian12-larkspur-hard`, `mint21-ledger-hard`, `freebsd15-skyline-hard`, plus the engine support they need (extended-attribute store, DCSync right, GPO version bump). **Do not read their yaml if you will play them.** |
| bluefire branch `docs/windows-host-runbook` (fork, no PR) | the Windows host's own `RUNBOOK-WINDOWS-HOST.md` and `lab/proxmox/tools/` helpers. The Linux host's counterpart `RUNBOOK-LINUX-HOST.md` is still to be written |
| bluefire PR (this docs work) | AGENTS.md, CHANGELOG.md, RUNBOOK.md, this file, doc fixes |
| toolkit `main` | Linux scripts, `freebsd/` scripts, `recon.sh`, `forensics-answer.py` |
| toolkit `windows` | `main` as of an older point plus `windows/` (PowerShell: CP-Run, CP-Extras, Full-Audit, Forensics-Report, Hunt). It does **not** yet contain the newest Linux and FreeBSD work on `main` |
| toolkit PR #11 (open, base `windows`) | newest Windows fixes: Group Policy files (local and domain), DCSync rights, Default and logon profiles, COM-handler tasks, Mozilla and LibreOffice prefs, more forensics evidence |
| Open decision | whether `windows` is merged into `main` (the merger, Ian, decides). Until then the two branches get separate PRs with matching AGENTS.md and CHANGELOG |

## Blind-test results so far

Scores come from `lab/proxmox/results.ndjson`, which is git-ignored and kept by each host; the coordinator holds the
combined copy. Recorded in the repo history and the first practice rounds (2026-12-10, Windows Server 2022, config
written from README and report only, toolkit commit shown in each line):

| Scenario | Score | Misses |
|---|---|---|
| `winserver2022-web-hard` | 212 / 212 | none |
| `winserver2022-files-hard` | 218 / 218 | none |
| `winserver2022-print-hard` | 215 / 223 | 2 (Point and Print restriction, CCleaner; fixed in the toolkit afterwards) |
| `winserver2022-office-hard` | 219 / 219 | none |
| `winserver2022-clinic-hard` | 215 / 220 | 1 |

Later rounds on 11 other Windows scenarios were mostly 100% after toolkit fixes (many were replays, not first passes).
**The `blind-1` first-pass and replay scores are not in git.** Ask the coordinator for the `results.ndjson` lines whose
`note` says `first pass` / `replay`, and add a table here when you have them. Keep first-pass and replay numbers
separate (RUNBOOK section 6).

## What to do next

1. **Blind-2.** A scenario author (not the player) writes the next batch on a `blind-2` branch. Aim for the weak
   spots the blind-1 misses showed, and for OS coverage where there is none (Ubuntu 22.04/24.04, Mint 22). Run `make test`
   on the branch; hosts play without opening the yaml (RUNBOOK section 6).
2. **Regression sweep.** Replay every ready-made scenario (29 now, 34 with blind-1 once it is merged and no longer blind)
   with the current toolkit, three VMs at a time per pool, Windows cycle 2 Server/1 Win11 then 2 Win11/1 Server, one VM
   per Linux distro. Log each with `note: regression sweep`. Anything below 100% is either a toolkit bug (fix, replay) or
   a scenario bug (report to the author).
3. **Decide `windows` into `main`.** Merger's call. Options: merge `windows` into `main` (one history, one README, `windows/`
   beside `freebsd/`), or keep two branches and merge `main` into `windows` regularly. Whichever is chosen, update the
   toolkit's AGENTS.md and `pve.ps1` (`$CpZip`/`$CpDir` name a fork branch of the toolkit).
4. **Get blind-1 and docs PRs merged**, then ask the hosts to send `RUNBOOK-WINDOWS-HOST.md` (exists) and
   `RUNBOOK-LINUX-HOST.md` (to write) by patch.
5. **Pipeline hardening (small PRs):** make the toolkit checkout path and `$CpZip` in `pve.ps1` configurable
   (environment variable, no hard-coded user path); stop tracking `lab/proxmox/pve.json`
   (`git rm --cached lab/proxmox/pve.json`, after each host has its own copy; it names the cluster's node and storage);
   rotate the API token after the competition season (it was once pasted in a chat).
6. **Open TODO items** in [TODO.md](../TODO.md): lived-in images, more Windows policy and rights checks, AD and IIS
   depth, more forensics question types.

## Where things live

| Need | Go to |
|---|---|
| Rules, build and test commands, do-not-commit list | [AGENTS.md](../AGENTS.md) |
| Run a round, setup, blind protocol, patch flow, failure playbooks | [lab/proxmox/RUNBOOK.md](../lab/proxmox/RUNBOOK.md) |
| Why something changed | [CHANGELOG.md](../CHANGELOG.md), then `git log` |
| Write a check | [NEW_CHECK.md](NEW_CHECK.md); the generated catalog is [CHECKS.md](CHECKS.md) |
| Write a scenario | [CONTRIBUTING.md](../CONTRIBUTING.md), [DESIGN.md](DESIGN.md) |
| Toolkit side: turn a README into a config | in the toolkit repo: `windows/CONFIG-FROM-README.md` and `docs/config-from-readme-linux.md` |
| Credentials | environment variables on each host and `lab/practice-vms.json` (never in git); ask the coordinator |

## First hour checklist

1. Clone both repos; run `make test` in bluefire and the toolkit's tests (AGENTS.md of each).
2. Read the RUNBOOK; set the environment variables; run `Get-PveInfo` to prove the token works.
3. Ask the coordinator for the current `results.ndjson` and the state of PR #8, PR #11 and `blind-1`.
4. Pick one practice VM, play one round start to finish, send the patch for anything you fix.
