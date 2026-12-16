# bluefire independent tests

Written from what a competitor, CyberPatriot and the CIS benchmarks need, not from what the code does. Read in this order:

1. [`TEST-PLAN.md`](TEST-PLAN.md): the requirements (BF-C* checks, BF-S* scenarios, BF-E* engine, BF-B* builder, BF-P* parsers), their sources and the gap against the older tests.
2. [`FINDINGS.md`](FINDINGS.md): real bugs found (their tests are skipped with `KNOWN F-...`) and what is not proven.
3. [`MUTATION.md`](MUTATION.md): how strong the tests are, as numbers, and how to rerun them.
4. The how-to-run, file table and mutation instructions are in [`../docs/TESTING.md`](../docs/TESTING.md), section "The independent suite".

Quick start: `go test ./tests/...` (about 70 s; fakes only, nothing touches the machine). `BF_STRICT=1 go test ./tests/invariants` shows the known bugs as failures.
CI: `.github/workflows/ci.yml` runs everything with `make test`; `mutation.yml` measures the scores weekly.
