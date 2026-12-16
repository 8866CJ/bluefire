# Handoff: the independent test suite

Written by the `tests/independent-suite` session. Everything is on the `8866CJ` forks and in three PRs. Read this first, then the `tests/README*.md` of the repo you work in.

## PRs
- Bluefire: IRIT-able/bluefire#16 (into `main`)
- Toolkit, Linux/FreeBSD: IRIT-able/cp-linux-hardening#15 (into `main`)
- Toolkit, Windows: IRIT-able/cp-linux-hardening#17 (into `windows`; it also carries the two commits of #11)

## Why
Nearly all code and tests were written by AI, so passing tests proved little (blind scenarios scored 146/213, 116/206, 53/190, 0/152 while every test was green). The suite checks what is NEEDED: each repo has a requirements-first plan (`tests/TEST-PLAN*.md`, written before reading the implementation, with a gap matrix) from CyberPatriot rules, CIS/Microsoft baselines and the README contract (never remove listed users/admins, stop required services, remove required software, touch the scoring engine, lock out the current user).

## What was built
- Bluefire (`tests/`): `invariants/` Go tests (independent fixers for 21 check types, a pass/fail oracle over every scenario, engine reference model and properties, revert, forensics files, parser fuzz, server Origin/debug/answer-leak), `mutation/gomutate` (own AST mutator, stdlib only), `TEST-PLAN.md`, `FINDINGS.md`, `MUTATION.md`, `README.md`; `docs/TESTING.md` extended; CI `known-bugs` job and weekly `mutation.yml`.
- Toolkit Windows (`tests/`): `pester/` (fake host in `FakeHost.ps1`, a guard in `Common.ps1` that makes every state-changing cmdlet throw), `real/` (runs only on a GitHub runner with `C:\cp-test-sandbox`), `mutation/Invoke-Mutation.ps1`, `Run-Pester.ps1`, `TEST-PLAN-windows.md`, `FINDINGS-windows.md`, `MUTATION-windows.md`, `README-windows.md`; CI `tests-windows.yml`.
- Toolkit main (`tests/`): `bats/` (sandbox guard refuses to run outside a container or CI), `py/`, `mutation/mutate.py`, `TEST-PLAN.md`, `FINDINGS.md`, `MUTATION.md`, `README.md`; CI `tests.yml` (Debian 12, Ubuntu 22.04, FreeBSD 14.2 VM, on-demand mutation).

## How to run (never run hardening code on a real machine)
- Bluefire: `go test ./...` (about 70 s), `go test -short ./tests/invariants` (about 40 s). `BF_STRICT=1 go test ./tests/invariants` shows known bugs as failures.
- Windows: `pwsh tests/Run-Pester.ps1` (also in Windows PowerShell 5.1, the toolkit's shell). `CP_STRICT=1` shows known bugs as failures. `tests/real` does nothing off a CI runner.
- Linux/FreeBSD: only in a container or CI. `docker run --rm -e CP_TEST_SANDBOX=1 -v "$PWD":/w -w /w debian:12 ...` after installing bats-core 1.11, then `bats tests/bats`. FreeBSD runs only in the CI VM job.
- Mutation: Go `go run ./tests/mutation/gomutate -pkg ./internal/checks -tests ./tests/invariants -n 150 -seed 1`; Windows and bash via the on-demand CI `mutation` jobs (see each `README`). Same seed and sample for before and after. Score = killed / (killed + survived); compile-invalid mutants are not counted.

## Mutation scores, before -> after
| Area | Before | After |
|---|---|---|
| Go `internal/checks` | 63.3% | 70.0% |
| Go `internal/engine` | 53.8% | 61.5% |
| Go `internal/build` | 38.6% | 38.6% |
| FreeBSD library (`editors.bats`) | 28.7% | 28.7% |
| Linux `lib/common.sh` + `10-users.sh` | 0.0% | 27.6% |
| Windows `CP-Run.ps1` | NOT YET MEASURED (older test) | 65.8% (79/120) |

Windows "before": CI run 49876076630 on `8866CJ/cp-linux-hardening`, job `mutation (old)` (1 worker, takes hours; it was still running at hand-off). When it ends: `gh run download 49876076630 --repo 8866CJ/cp-linux-hardening`, read `mutation-old/mut-old.txt`, and fill the "Older test" row of `tests/MUTATION-windows.md` on branch `tests/independent-suite` in the toolkit. An earlier 100% Windows figure was invalid (module-path bug, fixed); ignore it. Low scores mean the code has many changes no test notices; the per-function tables in each `MUTATION*.md` list the survivors.

## Real bugs found (tests skipped with a finding id; code untouched; evidence in `tests/FINDINGS*.md`)
Windows:
- F-WIN-ADMINDIS, F-WIN-ADMINDIS2: `Invoke-UserAudit` (about line 312) and `Set-PasswordPolicy` (about line 350) disable the README-listed built-in Administrator.
- F-WIN-POLEXCL: `Get-BadPolEntries`/`Remove-BadPolEntries` remove all Defender exclusions, including `C:\CyberPatriot`.
- F-WIN-REQWILD: `-like` wildcards in `Test-Required`/`Test-RemoveListed`.
- F-WIN-SWFP, F-WIN-FILEFP: unanchored `hydra`/`steam`/`ncat`/`burp` and tool-file patterns (deletes `Johnson-...zip`).
- F-WIN-PSD1-ENC: BOM-less UTF-8 config read as ANSI on PowerShell 5.1.
- F-WIN-83PATH: `Resolve-QuestionPath` reads `RUNNER~1` as `~user/path`; the older `Test-AuditPreview.ps1` fails on a clean runner.

Linux/FreeBSD:
- F-LIN-CFGSYNTAX: bash 5.1 runs a config with an unclosed `(` as empty, exit 0.
- F-LIN-FQMULTI, F-LIN-FQSPACE: `forensics-answer.py` leaves the first of two blank `ANSWER:` lines; misses an unquoted path with a space.
- F-BSD-LOGORDER: `log_family` order is wrong on FreeBSD 14.2; the existing `test-audit.sh` fails there. F-BSD-TESTPAD is a test bug (`uniq -c` padding).

Bluefire:
- F-FQ-UTF16: a UTF-16 answer file is not read.
- F-REV-ACCT, F-REV-DIRS: revert leaves passwords, admin membership and policy values (fake host; check on a real VM) and empty directories.
- F-DBG-NORMALIZE: debug passphrase compared with the case-insensitive answer normaliser.
- F-SCHEMA-CRLF: `TestPublishedSchemaIsCurrent` fails on CRLF checkouts.
Everything the tests could compare with CIS agreed with CIS (password, lockout, UAC, SMB, LSA, WinRM, AutoPlay).

## Not covered yet
- Oracle: 72 checks (26 types) are not shown passable by an independent fixer (681 of 1348 scored checks covered on one seed).
- Domain controller behaviour (W-S10, W-H18), the inline `-Audit`/`-Verify` paths of `CP-Run.ps1`, real-image revert: need the Proxmox round harness; the tests are not written.
- Windows survivors with zero kills: `Find-BadFiles`, `Sync-Group`, `Use-CpConfig`, `Get-ScoredStart`, `Remove-BadSoftware`. Weak: `Get-AutoAnswer` 3/10, `Set-Services` 3/7.
- `internal/build` (38.6%) and the FreeBSD library (28.7%) barely improved.
- Bluefire CI `linux-targets (debian:13)` fails on a Debian mirror samba version skew (not from this work).

## Next
1. Finish the Windows "before" number (above).
2. Report the bugs to the code owners, fix them one at a time, then delete the matching `known()`/`Assert-Known`/`known_bug` marker; a marker whose bug disappears fails by design.
3. Extend the oracle fixers to the 26 uncovered check types; raise `internal/build` and the bash scores using the survivor lists.
4. Run the Proxmox harness for the DC and revert items.
5. Never commit image configs, answers, credentials, `pve.json` or `practice-vms.json`.
