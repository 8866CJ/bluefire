# Handoff: the Windows practice host (VM 131)

Written 2026-12-16 by the Windows-host pipeline agent (a Claude Code session on VM 131).
Read `lab/proxmox/RUNBOOK-WINDOWS-HOST.md` first. This file covers only what the runbook does not.

> Coordinator's note, added at commit time:
> - The runbook fix `c837d35` (§2, §6, §7 below) is already pushed and merged as bluefire PR #11. Nothing is left unpushed.
> - bluefire main is now 347144f and the cp-linux-hardening windows branch is 8abcf7b.
> - Rounds download the toolkit zip named by `BF_CPZIP` in `pve.ps1` (default: the fork branch `improve/audit-and-reports`). On a new VM, point it at the branch you want tested.

## 1. Who I was and what I did

I ran the Bluefire Windows practice pipeline from the Linux controller VM 131. The loop was:

1. Build a practice VM in colby-pool from a Windows scenario.
2. Write a cp-linux-hardening config blind from the round's `readme.txt` and `report.txt`.
3. Run the round and read the misses. Only after scoring, open the answer key to find the cause.
4. Fix the toolkit generally, with no Bluefire-specific names, and re-run until it scored 100%.
5. Ship the fix as a patch. Main pushed it.

Over about a week I played 24 scenarios (17 Server 2022, 7 Windows 11), about 109 rounds and replays. Every scenario reached 100%. The last rounds were a regression sweep on the final toolkit, `0617df6`: tax 199/209 (my own forensics mistake), state 214/214, dc 229/229.

What changed because of these rounds:

- **cp-linux-hardening** (fork `8866CJ/cp-linux-hardening`, branch `improve/audit-and-reports`)
  - Many Windows fixes, all pushed. The last batch is `0617df6`:
    - domain GPO `Registry.pol` cleanup that also raises the GPT.INI/AD version;
    - DCSync ACE removal;
    - the Default and `.DEFAULT` profile screensaver;
    - silent uninstallers run one at a time, with a wait;
    - forensics opening SMB shares and NETLOGON.
  - The vellum batch before that: policy files, AppInit, COM tasks, Mozilla prefs, LibreOffice macros, more forensics evidence types.
- **bluefire**
  - Linux port of `pve.ps1`.
  - Defender exclusion during builds.
  - BITS quoting fix and Defender `mpRetry` (PR #8).
  - Guest-agent retry logic.
  - The runbook and `lab/proxmox/tools/` (PR #9).
  - All merged to main (`48c3cc0`), except the one-line runbook fix in §2.

## 2. State of VM 131

| Path | Branch / commit | Notes |
|---|---|---|
| `~/bluefire` | `main-irit` @ `6149eff` | `lab/proxmox/pve.json` is modified locally. It is Ian's file: **never commit it.** |
| `~/bf-docs` (worktree) | `docs/runbook-merged` @ `c837d35` | 1 commit ahead of `irit/main`. It says section 8's fixes are all on main. Sent as `~/patches/bluefire-runbook-48c3cc0..c837d35.patch`. **Not pushed yet.** |
| `~/bf-blind` (worktree) | detached `683e0a0` | Used for blind builds of unseen scenarios. Leave it alone. |
| `~/bluefire-fix` (worktree) | `fix/windows-service-deps` @ `752e436` | Stale: the fix was cherry-picked and merged long ago. Safe to remove with `git worktree remove`. |
| `~/cp-linux-hardening` | `improve/audit-and-reports` = `fork/...` @ `0617df6` | Clean. |

Local-only files, all git-excluded via `.git/info/exclude`:

- `lab/proxmox/results.ndjson` (the score history);
- `lab/proxmox/rounds/`, `coach-keys/`, `lab/proxmox/vms/`;
- `lab/practice-vms.json` (secrets: never print it).

Other state:

- `~/patches/` holds every patch sent.
- `~/logs/` holds build and run logs.
- Scratchpad helpers (in `/tmp`, lost on reboot) are the same as `lab/proxmox/tools/` on main. Use those.
- colby-pool has 0 practice VMs. The templates, ISOs and `msi_cache` are kept.
- One tmux session, `pipeline`, exists. I did not start it.
- `PVE_*` token variables load only in login shells, so always use `bash -lc '...'`.
- There is no `make` and no `gh`: build with `go build` (runbook §1).

## 3. First 10 commands to resume

```bash
cd ~/bluefire && git status -sb && git fetch -q irit && git log --oneline -1 irit/main   # 1 check you are on current main; pve.json must stay dirty
git -C ~/bf-docs log --oneline irit/main..HEAD                                            # 2 is c837d35 pushed yet? if empty, yes
cd ~/cp-linux-hardening && git pull -q && git log --oneline -1                            # 3 pull the toolkit; rounds ship what the FORK has
sed -n 1,80p ~/bluefire/lab/proxmox/RUNBOOK-WINDOWS-HOST.md                               # 4 re-read setup, capacity, the round
sed -n 1,200p ~/cp-linux-hardening/.claude/skills/cp-config-windows/SKILL.md              # 5 the config-writing skill (does not auto-load)
cd ~/bluefire && bash -lc 'pwsh -NoProfile -Command ". ./lab/proxmox/pve.ps1; Get-PveVms | Format-Table -Auto"'   # 6 the pool should be empty
tail -5 lab/proxmox/results.ndjson | python3 -m json.tool --json-lines | head -40          # 7 the latest rounds
ls scenarios/ | grep -E 'winserver2022|windows11'                                          # 8 the scenarios available
tmux new -d -s build1 "bash -lc 'cd ~/bluefire && pwsh -NoProfile -Command \". ./lab/proxmox/pve.ps1; New-PvePracticeVms winserver2022-<scn>-hard\" 2>&1 | tee ~/logs/build1.log'"   # 9 build (runbook §3)
bash lab/proxmox/tools/buildwatch.sh                                                       # 10 run in the background; returns on DONE or FAILED
```

Then follow runbook §3: `Start-PveRound`, the config, `Invoke-PveRun`, read the misses, log, `Remove-PveVm`.

The config-writing procedure is now also in plain docs: `windows/CONFIG-FROM-README.md` in cp-linux-hardening (the SKILL.md points there).

## 4. Score history (best per scenario; run = hardening run start to final score)

| Scenario | First pass | Best | Best run |
|---|---|---|---|
| Server 2022 backup | 218/218 | 218/218 | 3m34s |
| clinic | 215/220 | 220/220 | 3m45s |
| dc | 223/229 | 229/229 | 4m07s |
| dc2 | 153/187 | 187/187 | 3m39s |
| devweb | 194/216 | 216/216 | 4m06s |
| files | 218/218 | 218/218 | 3m10s |
| ftp | 217/224 | 224/224 | 3m50s |
| harbour (blind) | 146/213 | 213/213 | 6m25s |
| media | 219/219 | 219/219 | 3m36s |
| medium | 119/124 | 124/124 | 3m31s |
| mixed | 310/313 | 313/313 | 3m35s |
| netops | 209/217 | 217/217 | 3m29s |
| office | 219/219 | 219/219 | 3m39s |
| print | 215/223 | 223/223 | 3m47s |
| relay | 188/224 | 230/230 | 2m31s |
| state | 0/214 (failed round, not a toolkit miss) | 214/214 | 4m27s |
| web | 212/212 | 211/211 (another seed) | 3m42s |
| Win11 design | 228/230 | 230/230 | 5m11s |
| dispatch | 220/220 | 220/220 | 6m01s |
| school | 213/223 | 222/222 | 6m18s |
| shelter | 201/206 | 206/206 | 5m32s |
| survey | 181/184 | 184/184 | 6m00s |
| tax | 209/209 | 209/209 | 4m20s |
| vellum (blind) | 116/206 | 206/206 | 11m46s |

Other notes on the history:

- Maximum scores vary by seed.
- 6 builds failed (Defender cloud ML killing `bluefire.exe`, BITS quoting, a Defender service restart, guest-agent restarts). All were fixed in bluefire.
- Typical round from `Start-PveRound` to the final score: 9–17 min. Server is about 4 min of hardening; Win11 is about 5–6.
- Full rows are in `results.ndjson`, with misses, causes and fix commits.

## 5. Lessons the runbook does not capture

**Writing configs**

- Start from that scenario's last 100% config and change only what the new report says: names, answers, files. Never copy answers across seeds. Forensics answers, ports and accounts change every seed.
- Read `report.txt` **unfiltered**, top to bottom, for every forensics question.
  - The tax miss: I ran `grep -v Edge` to cut noise, and it hid the planted task `\EdgeUpdateTaskMachineUA2`, so I answered with the wrong task.
  - Never filter out what an attacker would name to blend in (Edge, Google, OneDrive, Microsoft-looking names).
- Authorized users, admins and required services come only from `readme.txt`. When the README lists a service or program as required, keep it even if the report flags it.
- Forensics questions about "the file in X" usually want a hash or content. Answer exactly the format the question asks for.

**Diagnosing misses**

- Separate *toolkit miss*, *config miss* and *operator miss* in the log. Only toolkit misses justify a fix. Fix them generally, for a real CyberPatriot image: no seed, file or Bluefire names.
- The guest runs Windows PowerShell 5.1.
  - No `??`, ternary or `-Parallel`.
  - Files must be UTF-8 without BOM.
  - Watch dynamic scoping: a scriptblock that uses `$Do` inside a function with a `$Do` parameter recursed forever. Use distinct parameter names.
- Two NSIS uninstallers at once collide. Uninstall silently, one at a time.
- Domain controllers: local `Registry.pol` is not enough.
  - GPO edits need the GPT.INI version bump (+1 machine, +65536 user) and the AD `versionNumber`, or clients ignore them.
- When testing a toolkit change with an overlay before pushing:
  - a round re-downloads the fork zip and overwrites the overlay, so re-apply it after `Start-PveRound`;
  - use unique temp names, because locked chunk files happen.

**Running the pipeline**

- A build stuck near 30% for hours was Defender killing `bluefire.exe` (now excluded during builds). Do not trust the host progress bar: check the guest's `C:\Windows\Temp\bf-build.log` and whether `bluefire.exe` is alive.
- Background-task notifications reach the session only when it is idle. Do not assume a round is still running because no notice came; check the log.
- Capacity: 3 VMs at a time is the real limit (runbook §2).

## 6. Open issues and ideas

- `c837d35` (runbook wording) needs pushing.
- The regression sweep covered only 3 of 18 scenarios on `0617df6`. The other 15 were not re-played on the final toolkit.
- `Test-AuditPreview` times out (300 s) under Linux pwsh. Main says it passes on Windows; it would help to make it faster or skippable on Linux.
- No Wireshark/Npcap hangs were seen on the later netops and dispatch builds. Keep watching: more than 20 min stuck means report it.
- Idea: a `results.ndjson` summarizer in `lab/proxmox/tools/`, giving best per scenario, first pass, and run time (I used ad-hoc Python).
- Idea: a lint step in cp-linux-hardening that rejects PS7-only syntax and BOMs before pushing.

## 7. What I'd do next

1. Push `c837d35`.
2. Finish the regression sweep on the current toolkit: all 24 scenarios with fresh seeds, Server 2022 first, 3 at a time.
3. Run blind rounds on any new scenarios. The blind first passes (vellum 56%, harbour 69%) show where the toolkit is still weakest: domain GPOs, profile hives and unusual persistence.
4. Remove the stale `~/bluefire-fix` worktree.
