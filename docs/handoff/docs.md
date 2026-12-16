# Handoff: documentation (written 2026-12-16)

For the next agent or person who owns the docs. Everything here is plain files in git; nothing depends on a chat tool.

## What was built

| Item | Where | Notes |
|---|---|---|
| Agent rules | `AGENTS.md` in bluefire and in both toolkit branches (`main`, `windows`) | Single place for rules: layout, build/test commands, safety, do-not-commit list, commit and PR conventions. `CLAUDE.md` is one line pointing to it. |
| Change logs | `CHANGELOG.md` in bluefire, toolkit `main`, toolkit `windows` | Built from full git history, newest first, grouped by author date, one line per change with the short hash. A "Pending" section lists unmerged work. |
| Pipeline runbook | `lab/proxmox/RUNBOOK.md` | Roles, setup, pools and caps, round loop, `results.ndjson`, blind-test protocol, patch/PR flow, failure playbooks. `PVE.md`, `PVE-LINUX.md`, `HANDOFF.md` are one-line pointers to it. |
| Host runbooks | `RUNBOOK-WINDOWS-HOST.md` (+ `tools/`), `RUNBOOK-LINUX-HOST.md` | Written by the hosts, not by this session. RUNBOOK.md sections 10 and 11 point to them. |
| Config guides | toolkit `docs/config-from-readme-linux.md`, `windows/CONFIG-FROM-README.md` | The README-to-config procedure, for any agent. `.claude/skills/*/SKILL.md` are short pointers only. |
| Start-here page | `docs/HANDOFF-TO-NEW-AGENT.md` | State, open PRs and branches, blind results, next steps. Update it when any of those change. |
| Example configs | `lab/proxmox/pve.example.json`, `pve-linux.example.json` | Copy to `pve.json` on each host; never commit the copy. |

Also done: stale README/CONTRIBUTING/TODO/DESIGN/DECISIONS/NEW_CHECK/TESTING in bluefire and README/catalog/coverage/`windows/README.md` in the toolkit were audited against the code. `pve.ps1` now reads `BF_CPREPO` and `BF_CPZIP` (see RUNBOOK 3.2 and 3.4).

## Conventions to keep

- **Every change adds one CHANGELOG line** under today's date (create the heading if missing, newest on top), in the same commit. Plain words: what changed and what it fixes. Short hash after merge, PR number before. Unmerged work goes in "Pending" and moves into the dated history when it merges. Toolkit entries name the script touched.
- **Where info lives:** rules in `AGENTS.md`; how to run rounds in `RUNBOOK.md`; current state and next steps in `HANDOFF-TO-NEW-AGENT.md`; history in `CHANGELOG.md`; design choices in `docs/DECISIONS.md`; open work in `TODO.md`; check kinds in `docs/CHECKS.md`. Do not copy rules into other files; link to `AGENTS.md`.
- **Generated files:** `schema/scenario.schema.json` and `docs/CHECKS.md` come from `make docs`; CI fails if they differ. Compare with `git -c core.autocrlf=false show HEAD:<file>` on a Windows laptop (CRLF checkouts fail the schema test).
- **No secrets or identifiers in any doc:** no IPs, host or node names, token ids, passwords, coach passphrases, competition data. Name the environment variable or file instead.
- **No AI attribution** in commits or PRs (no co-author trailer, no "Generated with" footer).
- **Blind scenarios:** never describe a blind scenario's checks in a doc before its first pass is scored.
- Keep the toolkit's `main` and `windows` AGENTS.md and CHANGELOG matching in style until the merge decision is made.

## Known loose ends

1. **`lab/proxmox/pve.json` is still tracked.** It names the cluster node and storage (no tokens or IPs). Untrack with `git rm --cached lab/proxmox/pve.json` once every host has its own copy; the file is in `.gitignore` already. Comments in `pve.ps1`, `pvel.ps1`, `watch.ps1` still name the owner and the storage.
2. **toolkit `collect.sh`** has a private LAN IP as its default upload target (lines 4 and 7). Replace with an environment variable or a required argument.
3. **toolkit `windows/configs/`:** `server.psd1` is a tracked example holding practice forensics answers and a practice scenario name; `win11-cp19-r2.psd1` and `server2022-cp19-r2.psd1` hold real-looking CP19 account names. Decide whether to blank them. Only these three may be tracked; `windows/configs/bf-*` never.
4. **Shared `.git/info/exclude` hides `lab/`** in the coordinator's checkout, and git worktrees share it. New files under `lab/` are then silently untracked: use `git add -f` and check `git status` before committing (this nearly dropped RUNBOOK.md from a commit).
5. **toolkit `freebsd/tests/test-audit.sh`:** the `log_family oldest first` test fails when `mktemp -d` returns a name with a dot, because `log_family` sorts with `sort -t. -k3,3nr`. A test problem, not a script bug. Also `test-forensics.py` needs the `grp` module (Unix only).
6. **`windows/tests/Test-AuditPreview.ps1`** passes only in Windows PowerShell 5.1 on Windows: it fails under PowerShell 7 (no RIPEMD160) and stalls under `pwsh` on Linux.
7. **toolkit `windows` branch lacks `main`'s FreeBSD and `recon.sh` work** until Ian decides how the branches join; the two changelogs differ for that reason.
8. **Not recorded in git:** `results.ndjson` (each host keeps its own). Blind-2 results will need adding to `HANDOFF-TO-NEW-AGENT.md`.
