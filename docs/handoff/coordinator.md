# Handoff: coordinator (Colby's laptop)

Written 2026-12-16, before the move from a Claude-session swarm to a Grok-API VM.
Start with `docs/HANDOFF-TO-NEW-AGENT.md` and `lab/proxmox/RUNBOOK.md`. This file is what the coordinator knew that those don't say.

## The role

The coordinator sat between Colby and every other worker. It:
- relayed scores and decisions;
- turned the pipeline hosts' local commits into pushed branches and PRs;
- reviewed every change before it went upstream;
- kept the blind test blind.

It had GitHub write access to Colby's forks. The pipeline hosts had none, and only the merger can merge into IRIT-able.

| Worker | Where | Does |
|---|---|---|
| Windows host | Proxmox VM 131 | Server 2022 / Windows 11 rounds, toolkit Windows fixes, Bluefire Windows checks |
| Linux host | Proxmox VM 134 | Debian 12 / Mint 21.3 / FreeBSD 15.2 rounds and their fixes |
| Scenario author | Ian's PC | writes blind scenarios (`blind-1`, `blind-2`), never plays them |
| Merger | Ian's PC | reviews and merges PRs into IRIT-able |
| Coordinator | Colby's laptop | everything in the list above |

## The patch flow (how host work reached GitHub)

1. A host commits locally. It sends a patch file (`git format-patch base..tip`, often gzipped) with its sha256, base and tip.
2. Colby downloads the file into `Downloads`.
3. The coordinator:
   - checks the sha256;
   - lists the commits and files;
   - greps for attribution trailers, IPs, tokens, competition passwords, `configs/bf-*`, `.pyc` and answers.
4. It applies the patch: `git checkout -B <branch> origin/<base>`, then `git am --keep-cr -3 <file>` (`zcat file | git am ...` for .gz).
5. It runs the checks:
   - toolkit: `windows/tests/Test-AuditPreview.ps1` in Windows PowerShell 5.1, parse every `.ps1`, `bash -n`, `freebsd/tests/*.sh`;
   - Bluefire: gofmt on `git -c core.autocrlf=false archive` output, `go vet` for Windows and Linux, `GOOS=freebsd go build`, `go test ./...`.
6. It pushes to the `fork` remote and opens a PR into IRIT-able with `gh pr create`.
7. It asks the merger to merge, then fast-forwards the fork's `main`/`windows` to match.
8. It tells the host the new tip, and the host does `git reset --keep` onto the pushed branch.

Smaller trees: a host can name its tree hash, and the coordinator compares it after `git am`. Matching trees proved the apply was exact.

## Rules that bit, or nearly did

- **No AI attribution anywhere:** no Co-Authored-By trailer and no "Generated with ..." footer in PR bodies. Colby's standing rule. (The footer also made an automated safety check refuse `gh pr create`.)
- **Never touch the `C:\CyberPatriot` Defender exclusion.** It protects the real scoring engine.
- **Public repos.** Never commit:
  - image configs (`windows/configs/bf-*`), forensics answers, `lab/rounds`, coach keys;
  - `practice-vms.json`, tokens, ISOs, installers;
  - competition passwords from the State-round write-ups.
- **Blind means blind:**
  - Players never open a blind branch's yaml, `docs/testdata` goldens, coach keys or diff before the first pass is scored.
  - Build failures on a blind scenario get diagnosed by someone else, and only the cause comes back.
  - Record anything that leaked (e.g. "Debian has a sysctl check").
  - Do not merge `blind-2` into `main` until it has been played.
- **"Delete what you created"** means practice VMs only. Templates, ISOs, `msi_cache` and the host VMs stay; deleting templates needs Ian's yes.
- **Line endings on Windows (`core.autocrlf=true`):** `TestPublishedSchemaIsCurrent` fails on the working copy even when the committed schema is right. Compare with `git -c core.autocrlf=false show`. Also run gofmt on archived content, not the working tree.

## History in one screen

- 2026-12-11: the real CyberPatriot State Round, a Server 2022 domain controller, scored 97/100 (37/38 checks). Every miss became a toolkit fix and a Bluefire check (`winserver2022-state-hard`, `-dc-hard`).
- 2026-12-15/16: hand-made hard scenarios on both hosts, all 95-100% after fixes, but written by the same agents that fixed the scripts.
- **blind-1** (a different author), first pass, then best replay:

  | Scenario | Blind first pass | Best replay |
  |---|---|---|
  | harbour (Server 2022) | 146/213 | 213/213 |
  | vellum (Windows 11) | 116/206 | 206/206 |
  | larkspur (Debian) | 53/190 | 190/190 |
  | ledger (Mint) | 45/149 | 143/149 |
  | skyline (FreeBSD) | 0/152 | 152/152 |

  This was the real measure: self-written scenarios hid gaps.
- The Windows regression sweep after the blind fixes: state 214/214, dc 229/229, tax 199/209. The one tax miss was a human forensics-answer error: a grep hid the right line.
- Docs, `AGENTS.md`, dated CHANGELOGs and runbooks were merged. The independent test suite (mutation-checked) is in its own PRs; see `test-suite.md`.

## State at handoff

- Toolkit (IRIT-able/cp-linux-hardening): `main` 47b13fd (Linux/FreeBSD); `windows` 8abcf7b. Whether to merge windows into main is Ian's open decision.
- Bluefire (IRIT-able/bluefire): `main` 347144f; `blind-1` b88830f, played; `blind-2` 8f72a7a (contains blind-1 plus the pf fix), unplayed.
- Proxmox: no practice VMs. Templates are kept: Windows ws2022/win11, and Linux debian12, mint213, freebsd15, mint22.
- Rounds download the toolkit zip named by `BF_CPZIP` in `pve.ps1`. The default is now IRIT-able `main` (the windows branch was merged into main on 2026-12-16). Set it only to test an unmerged branch.

## What to do next, in order

1. Set up the new VM from `RUNBOOK.md` and the two host runbooks. Prove it with one known regression round per platform; it should match the scores above.
2. Play blind-2 blind (5 scenarios), recording first-pass and replay scores separately.
3. Merge the independent test suite and make its CI green. Fix the real bugs it lists.
4. Close the open items:
   - the Mint forensics fix tested only offline;
   - the targeted-upgrade default (does any scored OS-update check need the full upgrade?);
   - the Linux full-upgrade time;
   - windows into main.
5. Ask for blind-3 from a different author than the one who fixes the scripts.

## Judgment lessons

- Never trust "tests pass" alone. Blind first-pass scores and mutation scores are the evidence.
- A fix that silently picks a side in a contradictory config can cost penalties. Stop and make the human decide.
- Read the toolkit's full forensics report; don't grep it.
- When a build fails, first suspect the scenario or the harness (stock-line needles, sysctl.d ordering, wiped history), not the toolkit.
- Keep each worker's scope narrow and its messages self-contained. Workers act on exactly what they are told.
