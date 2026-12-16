# Mutation scores (Go)

Tool: `tests/mutation/gomutate` (standard library only; no third-party mutation tool was installed). It plants one defect at a time
in a copy of the repository: negate an `if`, flip a comparison / `&&` / `||` / `+` / `-`, flip `return true/false`, delete a call.
Same seed 1 and sample size for before and after, so the same mutants are drawn. Mutants that do not compile are not counted.
Run on Windows (files for other OSes are skipped). How to rerun and how to read a score: `docs/TESTING.md`, "Rerunning mutation testing".

| Area | Sample | Before: the package's own tests | After: plus `tests/invariants` | Change |
|---|---|---|---|---|
| `internal/checks` | 250 (150 valid) | 63.3 % (95 killed, 55 survived) | 70.0 % (105 / 45) | +6.7 |
| `internal/engine` | 250 (234 valid) | 53.8 % (126 / 108) | 61.5 % (144 / 90) | +7.7 |
| `internal/build` | 120 (101 valid) | 38.6 % (39 / 62) | 38.6 % (39 / 62) | 0 |

(The engine row after is a second run, made after the control-page and group-scoring tests were added; the first "after" run, before them, gave 55.6 %.)

## What this says

* The older tests are not weak everywhere: for `checks` they already killed about two thirds of the defects, because every check type has a full lifecycle fixture.
* The new suite helps where it tests behaviour the lifecycle tests do not: the scoring rules (`score.go`), the control page and its Origin check (`server.go`).
* It does **not** help `internal/build`: the builder is exercised end to end by the older tests, and the new suite builds every scenario only as a means to something else. A defect in the builder that still produces a scoreable image goes unnoticed (62 of 101 survive). That is the largest known gap.
* Survivors in `checks` are spread across the 40 modules (4-6 per file): odd branches such as ufw output parsing, MySQL accounts, snap removal. They need per-module tests, not scenario-level ones.
* `internal/engine/notify*.go` (notifications) and `report.go` (HTML) are barely tested by either suite (2 of 17 and 1 of 11 killed).
* These are sampled numbers (about 100-250 mutants per area); read them as plus or minus 5 points.

Raw results (every mutant, with file, line, change and result) are the `before-*.json` / `after-*.json` artifacts of the `mutation` workflow;
the first measurement is also kept outside the repository (`base-*.json`, `after-*.json`, `after2-engine.json`).
