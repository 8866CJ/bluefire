# Contributing

Thanks for helping. Bluefire is a teaching tool, so clarity beats cleverness.

## Ground rules

* **Defensive training only.** Planted artifacts must be inert stand-ins:
  listeners bind to loopback (or the scenario's `bind_addr`) and run nothing,
  nothing connects out, nothing spreads. Every such artifact sets `Desc.Inert`
  and is removed by `Revert`.
* **Offline.** No network access at build, inject or scoring time. New Go
  dependencies need a very good reason and must be vendored (`go mod vendor`).
* **Original work.** Do not copy code from other scoring engines, and do not
  imitate any competition's client, branding or README wording.
* **Never test on a real workstation.** Use the fake host (`internal/host/fake*.go`:
  Linux, Windows and FreeBSD), a container (`test/docker/`) or a throwaway VM.

## Workflow

1. Always build with the vendored modules (`-mod=vendor`; the Makefile does).
   `make test` must pass: `go vet` for Linux, Windows and FreeBSD, unit tests,
   golden tests and the end-to-end tests on the fake hosts.
2. A new or changed check also needs a real-system run. For Linux,
   `test/docker/run.sh <base-image>` must pass for at least one target
   (`ONLY=<type-prefix>` runs just yours). For Windows checks, CI runs
   `bluefire selftest` on a real Windows Server 2022 machine (you can run it in a
   throwaway Windows VM; `--only PREFIX` narrows it to your type). There is no FreeBSD CI job; run
   `bluefire selftest` in a throwaway FreeBSD 15 VM if you touch FreeBSD code.
3. If README or answer-key output changes on purpose:
   `go test ./internal/docs -update`, then review the diff in `internal/docs/testdata/`.
4. `make docs` after adding a check type or scenario key (schema and catalog are
   generated; CI fails if `schema/` or `docs/CHECKS.md` is out of date).
5. `gofmt` must report nothing: CI runs `test -z "$(gofmt -l cmd internal scenarios)"`.
6. Record any design decision in `docs/DECISIONS.md`: the choice, the
   alternatives, and why.

CI (`.github/workflows/ci.yml`) runs, on every push and pull request: a check
that the vendored modules are complete (offline build), the `gofmt` check,
`make test`, `make docs` plus `git diff --exit-code schema docs/CHECKS.md`, a 30-second
fuzz of the scenario loader, and `make build` (cross-compile for Linux, Windows
and FreeBSD). Then the `linux-targets` job runs the container harness for six
Linux bases, and the `windows` job runs `bluefire selftest` and
`test/windows/e2e.ps1` on a Windows Server 2022 runner.

Make targets: `build` (= `linux` + `windows` + `freebsd`), `test` (runs `vet` first),
`vet`, `schema`, `docs` (= `schema` + the check catalog), `fuzz` (`FUZZTIME=60s` by
default) and `clean`.

## Adding a check

Follow [docs/NEW_CHECK.md](docs/NEW_CHECK.md). A check is done when it has all
four functions, a fixture, and passes the lifecycle harness on the fake host
and on a real target.

## Adding a scenario

Put it in `scenarios/` and run `go test ./internal/docs -update` to create its README
and answer-key goldens in `internal/docs/testdata/` (review them). `make test` then
checks, on several seeds, that it validates, builds to exactly 0 points with no
penalties, leaves nothing readable on the image, and reverts cleanly (on the fake
host of its target OS).

For a Linux scenario that should also run on a real system, give it a reference fix
script in `test/fix/<scenario>.sh`, add a `run` line to `test/docker/all.sh` and an entry
to the `linux-targets` matrix in `.github/workflows/ci.yml`. Windows scenarios other
than `windows11-easy` (the one CI builds with `test/fix/windows11-easy.ps1`) and the
FreeBSD scenario have no real-system fix script in the repo.

## Code style

`gofmt`. Comments explain why, not what. Error messages say what the user can
do next. Evidence strings are written for a coach reading the debug view.

## Reporting problems

Include the scenario file, the seed, the target OS and the output of
`bluefire validate`. Never attach a competition image or its answer key.
