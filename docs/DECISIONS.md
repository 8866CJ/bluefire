# Decisions

One entry per decision: the choice, what else was considered, and why.
Deviations from the original spec are marked **DEVIATION**.

## D1. Language: Go, two static binaries
- **Choice:** Go 1.27, `CGO_ENABLED=0`, cross-compiled for linux/amd64 and windows/amd64.
- **Considered:** Rust (static too, slower to iterate, Windows service + cross-compile needs more setup); Python (needs an interpreter on every guest, hard to ship offline, source is readable so the answer key leaks); PowerShell + Bash pair (two codebases, the Dark-Blue problem).
- **Why:** one codebase, one file to copy into a guest, trivial cross-compilation, standard library covers HTTP, crypto, embedding.

## D2. Dependencies: only `gopkg.in/yaml.v3` and `golang.org/x/sys`, vendored
- **Considered:** a JSON-Schema library, a web framework, a JS framework for the UI.
- **Why:** offline builds. Fewer dependencies means a smaller vendor tree to audit. A schema library would also validate decoded data and lose YAML line numbers, which the spec requires.

## D3. Own JSON-Schema-subset validator over YAML nodes
- **Choice:** `internal/schema` implements the subset we publish (type, properties, required, additionalProperties, items, enum, const, pattern, min/max, minItems, uniqueItems, oneOf, `$ref` to `$defs`) directly on `yaml.Node`.
- **Why:** every error carries line and column; all errors are collected.

## D4. Schema is generated from the check registry
- **Choice:** each check type declares its parameters once in Go; `bluefire schema` emits the JSON Schema; a test fails if `schema/scenario.schema.json` is stale.
- **Why:** the validator, the published schema and the builder UI forms cannot drift apart.

## D5. Semantic host interface instead of shelling out from checks
- **Choice:** checks call `host.Host` (users, services, packages, files, policy stores, registry).
- **Considered:** checks run commands directly and tests mock an executor.
- **Why:** one check implementation can serve Linux and Windows; the in-memory fake host lets every module's full lifecycle run in `go test` on any machine, including Windows modules on Linux.

## D6. Fixtures are mandatory
- **Choice:** a check type cannot register without at least one fixture providing `Fix` (and `Break` for penalty types).
- **Why:** makes "no check is done until all four functions pass the harness" mechanical.

## D7. Uniform Pass/Fail meaning
- **Choice:** `Pass` always means "good state"; penalty checks are ordinary checks with negative points that subtract while failing.
- **Considered:** separate penalty interface.
- **Why:** one state machine, one harness, and the scenario (not the code) decides whether a fact is scored or a penalty — required because the same software is required on one image and prohibited on another.

## D8. Safety interlock marker file
- **Choice:** `build --apply` and `selftest` need `/etc/bluefire-practice-vm`.
- **Why:** the tool deliberately weakens a machine; running it on a real workstation by mistake must be hard.

## D9. Tamper resistance is obfuscation plus authenticated state, and says so
- **Choice:** see DESIGN §5. Forensics answers are hash-only.
- **Considered:** fetching the key from a server (breaks "images score fully without the scoreboard"); TPM sealing (not available in most lab VMs).
- **Why:** matches "reasonable, not DRM".

## D10. **DEVIATION** — snapshot revert of a powered-off VM is not detectable without the scoreboard
- **Why:** after such a revert the disk is a self-consistent earlier state; there is no local witness. With the scoreboard the sequence regression is caught. Live reverts are caught locally as a time jump.

## D11. Password hashes computed in-process
- **Choice:** own sha512-crypt implementation with seeded salts; applied with `usermod -p`.
- **Why:** reproducible `/etc/shadow`; no dependency on `mkpasswd`/`openssl` in the guest.

## D12. Report is a static HTML file plus a loopback HTTP endpoint
- **Choice:** engine rewrites `ScoreReport.html` each tick (works from `file://`, the desktop shortcut opens it) and also serves `127.0.0.1:8640` for "score now" and team-ID entry.
- **Why:** the static file survives an engine crash and needs no port; the endpoint gives on-demand scoring.

## D13. Web builder talks to the local Go process for validation and YAML
- **Choice:** the SPA has no YAML parser; `/api/parse`, `/api/render`, `/api/validate`, `/api/readme` do the work.
- **Why:** one validator, zero JavaScript dependencies. Drafts autosave to `localStorage` and to a draft file on disk, so a reload (or a browser crash) loses nothing.

## D14. Scoreboard authentication: per-team HMAC keys derived from a round key
- **Choice:** update = JSON body + `HMAC-SHA256(HKDF(round_key, team_id), body)`, with a sequence number and timestamp.
- **Considered:** Ed25519 per image with enrollment (more ceremony for a coach setting up 6 VMs); TLS (certificate management in an air-gapped lab).
- **Why:** simple to set up; a leaked key only lets someone in the lab spoof scores, which the coach can cross-check against the image's own report.
