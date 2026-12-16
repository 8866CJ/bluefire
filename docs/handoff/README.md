# Session handoffs

The pipeline ran as several AI sessions. Before moving to a new agent, each wrote down what it knew that the code and runbooks don't say.

Read these in order:
1. `../HANDOFF-TO-NEW-AGENT.md`
2. `../../lab/proxmox/RUNBOOK.md`
3. the file for the role you are taking over.

| File | Role |
|---|---|
| `coordinator.md` | Colby's laptop: relayed results, turned host patches into PRs, reviewed everything, kept blind tests blind |
| `windows-host.md` | Proxmox VM running Server 2022 / Windows 11 rounds |
| `linux-host.md` | Proxmox VM running Debian 12 / Mint 21.3 / FreeBSD 15.2 rounds |
| `merger-admin.md` | merges PRs into IRIT-able; open decisions with Ian |
| `scenario-author.md` | writes blind scenarios (method only, no check details) |
| `test-suite.md` | the independent, mutation-checked test suite |
| `docs.md` | AGENTS.md, CHANGELOGs, runbooks; doc conventions and loose ends |

A file missing from this folder was not delivered before the switch. The role's runbook still applies.
