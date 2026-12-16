# Test plan: Bluefire (requirements first)

Written before the implementation was read in detail. Bluefire is a *referee*:
if it scores wrongly, every image built on it teaches the wrong thing. The
requirements below come from outside the code: how CyberPatriot scores and
penalises, what the CIS benchmarks and Microsoft baselines call a fix, and the
properties a scoring engine and a scenario builder must have.

## 0. Why

The existing tests were written by the engine's author. They show every check
passes its own lifecycle (inject, fail, fix, pass, revert) on a fake host. They
cannot show that:

* the *fix a player would plausibly make* is accepted, rather than only the one
  the author coded (blind scenarios written by a different author scored
  146/213, 116/206, 53/190 and 0/152 against the toolkit, partly because some
  checks matched stock lines that no player could change and some matched only
  one spelling of a fix);
* a stock (clean) image passes every "keep" check and fails no penalty check;
* a scenario is passable at all: apply every intended fix and reach the maximum.

## 1. Sources

| Tag | Source |
|---|---|
| CP-R | CyberPatriot rules and scoring: points for fixes, penalties for removing required users, services, software, "(you)" account, no negative points below the floor, time limits |
| CIS / MSB | CIS Benchmarks (Windows 11, Server 2022, Debian 12, Ubuntu 22.04, FreeBSD) and Microsoft baselines: the value that counts as hardened |
| DESIGN | `docs/DESIGN.md` (the contract: seal, tamper, scoring rules, the validation pipeline) |
| GEN | determinism, reproducibility, no information leak, safe on restart |

## 2. Requirements

### 2.1 Check invariants (every check type, every scenario)

For every check in every shipped scenario, on the fake host of its OS:

| ID | Requirement |
|---|---|
| BF-C1 | **Stock passes**: on a stock image (before inject), a "keep" or penalty check passes and a scored check does not already award points for what the stock image never had wrong. A scored check on a stock image is at the *clean* value only if the stock really is hardened (CIS), otherwise it must fail after inject |
| BF-C2 | **Inject makes it fail**: after inject, a scored check fails; a penalty check still passes |
| BF-C3 | **Revert restores**: revert returns the host to a state byte-identical to stock (the fake host exposes a state hash); revert twice is the same |
| BF-C4 | **A plausible player fix passes**: for each check, every spelling of the fix a real administrator would use (CIS command, GUI-equivalent, config-file edit, tool such as `ufw`, `sed`, `Set-ItemProperty`, `net user`, GPO) is accepted. The list of alternates per check type is in `tests/fixes/` and is written from CIS and the OS documentation, not copied from the check's own code |
| BF-C5 | **No check matches a stock line**: for each check that matches a line, key or pattern, that pattern does not match the stock file/registry/config (a check that the player cannot change is unfixable) |
| BF-C6 | **Penalty checks cannot be earned by a hardening step**: no plausible fix of a scored check also trips a penalty check (the player who follows CIS must not be fined) |
| BF-C7 | **A fix is local**: fixing check A does not make check B pass or fail unless B declares `requires`/`group` |
| BF-C8 | **Unknown is not Fail**: a query error never moves points (no fine, no award) |

### 2.2 Scenario oracle (differential)

| ID | Requirement |
|---|---|
| BF-S1 | Every shipped scenario builds to exactly 0 points on several seeds (nothing is pre-solved) |
| BF-S2 | Applying the scenario's own fixes (derived from each check's definition via the reference fixer, not from `test/fix` scripts) reaches the scenario maximum on the fake host: **every scenario is passable** |
| BF-S3 | The scenario maximum equals the sum of scored checks (pools, groups, `requires` and dedupe considered); a scenario whose reachable maximum is less than its stated maximum is a bug |
| BF-S4 | After the full fix, every penalty check still passes (the intended fixes never fine the player) |
| BF-S5 | Pool picks differ between seeds but each seed yields a passable scenario |
| BF-S6 | The generated README never contains an answer, a hash of an answer, or the injected value of any check (information leak) |
| BF-S7 | The generated answer key contains every scored check exactly once and sums to the maximum |

### 2.3 Scoring engine (CP-R, DESIGN)

| ID | Requirement |
|---|---|
| BF-E1 | Points = sum of passing scored checks (respecting `requires`, `group` modes, `after` ordering fines) minus active penalties; never below 0; never above the maximum |
| BF-E2 | Idempotent scoring: scoring twice with no change yields the same total; a check is paid once |
| BF-E3 | Penalties apply when a protected resource disappears and are lifted when restored; the penalty is not double counted across passes |
| BF-E4 | State survives restart; deleting the state file is detected; tampering with the sealed bundle is detected; a clock jump or reboot does not create or erase points |
| BF-E5 | Time limit stops scoring and freezes the score; a start button holds the clock |
| BF-E6 | A slow or hung check times out and is Unknown rather than stalling the engine |
| BF-E7 | The report endpoint never leaks answers; `/start` is not callable from a remote Origin |

### 2.4 Builder and loader (GEN)

| ID | Requirement |
|---|---|
| BF-B1 | The loader rejects every malformed scenario with a positioned diagnostic and never panics (fuzz) |
| BF-B2 | Build is reproducible for the same seed, different for different seeds; the journal lets `revert` undo a build |
| BF-B3 | A failed build rolls back: no half-planted image |
| BF-B4 | A scenario cannot name a check type, param or OS combination the engine does not support (semantic validation), including checks that need the other OS's host |
| BF-B5 | Builder never touches the "(you)" account's password, never plants in protected paths, never deletes anything outside its own journal |
| BF-B6 | `bluefire docs` output (CHECKS.md, schema) is current |

### 2.5 Parsers (GEN)

| ID | Requirement |
|---|---|
| BF-P1 | `host` parsers (passwd/shadow/master.passwd, rc.conf, pf rules, `net user`, `secedit` export, `reg query`, `sc qc`, `Get-Service`, `netstat`) never panic on empty, truncated, CRLF, BOM, unicode or very long input (property/fuzz) |
| BF-P2 | Parse then format round-trips for the formats we write |
| BF-P3 | Version comparison orders versions as the package managers do (dpkg, pkg, Windows) |
| BF-P4 | The forensics answer matcher accepts case/whitespace variants a player will type and rejects wrong answers; multi-answer questions need all answers |

## 3. Layers

| Layer | Tool | Proves | Runs |
|---|---|---|---|
| Invariants on fake hosts | `go test ./tests/...` (this directory), table driven over every check in every scenario | BF-C1..C8, BF-S1..S5 | laptop, CI |
| Differential oracle | same package: derive fixes from `check.Fix` + independent alternates, apply, score | BF-S2..S4 | laptop, CI |
| Engine properties | `go test` with `testing/quick` and seeded random scoring sequences against a reference model written in the test | BF-E1..E3 | laptop, CI |
| Parser fuzz | native `go test -fuzz` | BF-B1, BF-P1 | CI (short), nightly (long) |
| Mutation | `tests/mutation/mutate.go` (and `go-mutesting` if available) on `internal/checks`, `internal/engine`, `internal/build` | the suite's strength | CI weekly, laptop |
| Real systems | existing Docker, Wine and Windows runner jobs | BF-C* on a real OS | CI |

## 4. Mutation testing

Tool: `tests/mutation/mutate.go`, a small AST rewriter (negate conditions,
flip comparison and arithmetic operators, drop statements, remove `return`
values). For each mutant it applies the change in a temp copy, runs the chosen
test package with `-run` filters and a timeout, and records
killed/survived/compile-error/timeout. Scores before and after are in
`tests/MUTATION.md`.

## 5. Gap matrix

Existing: `TestLifecycleAllTypes` (every fixture: inject, fail, fix, pass,
revert, revert, identical), scenario validation and golden README tests,
`TestAllScenariosBuildClean` (0 points on several seeds), end-to-end tests for
three scenarios, engine tests for tamper, time limit, clock, ordering fines,
`FuzzLoad`, parser tests for BSD, Windows and password hashing.

| Req | Existing | Risk | New test |
|---|---|---|---|
| BF-C1 | partial (fixtures only, one stock variant) | H | `invariants_test.go` over every scenario check |
| BF-C2 | `TestLifecycleAllTypes` (fixtures, not scenario params) | M | `invariants_test.go` |
| BF-C3 | `TestLifecycleAllTypes` | M | `invariants_test.go` (state hash) |
| BF-C4 | none: the only fix is the one the author coded | **H** | `alternates_test.go` |
| BF-C5 | none | **H** | `invariants_test.go` stock-line scan |
| BF-C6 | none | **H** | `invariants_test.go` |
| BF-C7 | none | M | `invariants_test.go` |
| BF-C8 | `TestPolModuleReadErrorIsUnknown`, `TestPenaltyUnknownAndOrdering` | M | `engine_properties_test.go` |
| BF-S1 | `TestAllScenariosBuildClean` | M | covered; kept |
| BF-S2 | only 6 hand-written `test/fix/*.sh` in docker; no fake-host oracle | **H** | `oracle_test.go` (all 30 scenarios) |
| BF-S3, BF-S4 | partial (end-to-end on 3 scenarios) | H | `oracle_test.go` |
| BF-S5 | `TestSeedDeterminismAndVariety` | M | `oracle_test.go` on pool picks |
| BF-S6 | `TestReadmeNeverLeaksAnswers` | M | covered; extended with injected values |
| BF-S7 | `TestGolden` (3 scenarios) | M | `oracle_test.go` |
| BF-E1..E3 | named engine tests, example-based | M | `engine_properties_test.go` (reference-model property test) |
| BF-E4..E6 | tamper, state, clock, timeout tests | L | covered |
| BF-E7 | `TestAPI`, `ui_test` | M | `engine_properties_test.go` (Origin) |
| BF-B1 | `FuzzLoad` | L | covered |
| BF-B2, BF-B3 | `TestReproducibleBuild`, e2e | M | `build_properties_test.go` (rollback on injected failure) |
| BF-B4 | `semantic.go` tests partly | M | `oracle_test.go` (every check/OS pair) |
| BF-B5 | none | H | `build_properties_test.go` |
| BF-P1 | parser tests with examples | M | `parsers_fuzz_test.go` |
| BF-P2, BF-P3 | partial | M | `parsers_fuzz_test.go` |
| BF-P4 | `TestAnswerIn` (few cases) | M | `parsers_fuzz_test.go` |

## 6. Real bugs found

Recorded in `tests/FINDINGS.md`. A failing invariant is never fixed in this
branch: the test is skipped with a reason that links to the finding.

## 7. How to run this plan

`go test ./tests/...` (fakes only, about 70 s). Requirement ids (BF-C1, BF-S2, ...) appear in test names and comments in `tests/invariants/`. `BF_STRICT=1` shows known bugs (`FINDINGS.md`) as failures. Mutation: `tests/mutation/gomutate`; scores and how to read them: `MUTATION.md` and `docs/TESTING.md`.
