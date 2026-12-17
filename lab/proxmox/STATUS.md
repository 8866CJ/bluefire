# Read-only VM status for push.ps1 (`-StatusFile`)

The dashboard wants each practice VM's build progress, round step and live score. The old probe gets them with
`agent/exec` (a script as SYSTEM/root in the guest), which needs `VM.GuestAgent.Unrestricted`. That is too much for a
read-only pusher, so `push.ps1 -NoGuest` showed nothing. This page records the choice that replaces it.

## Decision: the guest writes an answer-free status file and the pusher reads it with `agent/file-read`

- **The guest side.** The build (`internal/build`) and the engine write `status.json` in the engine data directory:
  Linux and FreeBSD `/var/lib/bluefire/status.json`, Windows `C:\ProgramData\Bluefire\status.json`. It holds a stage
  name, check counts and the score totals: `{"stage":"checks","done":7,"total":20}` while building, then once per
  scoring pass `{"at":..,"stage":"scoring","score":{points,penalties,found,scored,max,elapsed,time_limit,seq,waiting,time_up,ended}}`.
  It never holds a check ID, description, evidence, answer or seed, and its score is a subset of `/api/report`, which
  the competitor can already see. The launchers (`linux/run.sh`, `freebsd/run-freebsd.sh`, `lab/fast/run.ps1`) write
  `{"stage":"failed"}` when they fail. The round loop (pve.ps1 and pvel.ps1 student jobs) writes the step name
  (`run`, `audit`, `forensics`) to `bf-loop/step` while a step runs: `C:\Windows\Temp\bf-loop\step` or `/var/run/bf-loop/step`.
- **The pusher side.** `push.ps1 -NoGuest -StatusFile` reads those two fixed paths per running VM with
  `GET /nodes/{node}/qemu/{vmid}/agent/file-read` and fills `vms[].build`, `vms[].round.step`, `vms[].score` and `vms[].state`.
  It sends no log lines: the build log names every planted check, so `build.tail` stays empty and so do the
  hardening-log counts (`round.cp_fixed`, `cp_warn`, `cp_last`). Without `-NoGuest` the old exec probe still runs.
- **Old VMs.** The status file and the step file come from the new build, engine and pipeline. VMs built before this
  change have no `status.json` and show `checking…`. New builds from this commit work.

## The privilege to add, and what it also allows

`VM.GuestAgent.FileRead` on the two practice pools only, for the pusher's user and its token (with privilege
separation a token gets the intersection of both):

```
pveum role add BfStatusRead --privs VM.GuestAgent.FileRead
pveum acl modify /pool/colby-pool   --users <user> --tokens '<token id>' --roles BfStatusRead
pveum acl modify /pool/colby-linux  --users <user> --tokens '<token id>' --roles BfStatusRead
```

Be clear about the cost. FileRead is not scoped to a path. The token can read **any file** on those VMs as SYSTEM or
root, up to 16 MiB per file. That includes `/etc/shadow`, the build log (which lists every
planted check by ID), the sealed bundle and the image secret, and so, with the public engine source, the whole answer key. It cannot run anything,
write anything or reach VMs outside the two pools. The code reads only the two paths above, so the
risk is a stolen token, not the pusher. On these disposable practice VMs that is an acceptable cost. It is still more
than PVEAuditor, and the owner of the token should know it.

## Options turned down

- **Exec probe (`VM.GuestAgent.Unrestricted`).** It runs any command as root or SYSTEM, so it is strictly more than FileRead.
- **The guest pushes its status out** (the engine POSTs to the dashboard). This needs no Proxmox privilege, but a
  dashboard credential would sit in every image, where the competitor can read it. The VMs would also need egress,
  and the repo rule is "offline: nothing connects out" (AGENTS.md).
- **Only `VM.GuestAgent.Audit`.** On PVE 9 it allows `get-osinfo`, `get-host-name`, `get-users`,
  `network-get-interfaces`, `get-fsinfo` and `fsfreeze-status` (qemu-server `API2/Qemu/Agent.pm`). The only one that
  could carry data is the host name or os-release, and changing those would alter the machine that the scenarios
  and the toolkit inspect. That is not workable.
- **A LAN status endpoint on the engine.** The engine listens on loopback only, by design. Opening a port changes
  the image's attack surface, which the toolkit is graded on.
