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
* **Never test on a real workstation.** Use the fake host, a container
  (`test/docker/`) or a throwaway VM.

## Workflow

1. `make test` must pass: vet for Linux and Windows, unit tests, golden tests
   and the end-to-end tests on the fake host.
2. A new or changed check also needs `test/docker/run.sh <base-image>` to pass
   for at least one target (`ONLY=<type-prefix>` runs just yours).
3. If README or answer-key output changes on purpose:
   `go test ./internal/docs -update`, then review the diff in `internal/docs/testdata/`.
4. `make docs` after adding a check type or scenario key (schema and catalog are generated).
5. Record any design decision in `docs/DECISIONS.md`: the choice, the
   alternatives, and why.

## Adding a check

Follow [docs/NEW_CHECK.md](docs/NEW_CHECK.md). A check is done when it has all
four functions, a fixture, and passes the lifecycle harness on the fake host
and on a real target.

## Adding a scenario

Put it in `scenarios/`, give it a reference fix script in `test/fix/` and add
it to `test/docker/all.sh`. The tests then check, on several seeds, that it
validates, builds to exactly 0 points with no penalties, leaves nothing
readable on the image, and reverts cleanly.

## Code style

`gofmt`. Comments explain why, not what. Error messages say what the user can
do next. Evidence strings are written for a coach reading the debug view.

## Reporting problems

Include the scenario file, the seed, the target OS and the output of
`bluefire validate`. Never attach a competition image or its answer key.
