# Testing

## Layers

| Layer | Command | What it proves |
|---|---|---|
| Unit, golden, end-to-end on the in-memory hosts | `make test` (runs `go vet` for Linux, Windows and FreeBSD first) | validator and line numbers, scoring rules (requires, groups, dedupe, ordering fines, Unknown), tamper detection, sealing, README/answer-key output, every check module's full lifecycle on the Linux, Windows and FreeBSD fakes, all 29 shipped scenarios build to exactly 0 points on several seeds (and their README and answer key match the goldens), reproducible builds, builder round trip, scoreboard, coverage |
| Fuzzing | `make fuzz` | no input can crash the scenario loader; every rejection carries a positioned diagnostic |
| Real Linux, containers | `test/docker/run.sh <base> [scenario fix-script]`, `test/docker/all.sh` (the six bases CI also runs) | every Linux check module against the real OS (`bluefire selftest`), then build → 0 points → reference fix script → full marks → stop a critical service → penalty |
| Real Linux, scoreboard and coverage | `test/docker/m5.sh` | an image reports to the scoreboard, coverage mode reports a fix script as 100 %, scoring continues with the scoreboard gone |
| Real Linux, virtual machine | `test/vm/qemu.sh <cloud-image> <scenario> <fix-script>` | the same in a real VM, plus a reboot: the engine restarts by itself and keeps its score |
| Windows registry API | Wine, `bluefire.exe selftest --no-accounts --only win.…` | the registry-backed Windows checks against a real Win32 registry implementation |
| Real Windows | CI job `windows` (Server 2022): `bluefire selftest` and `test/windows/e2e.ps1`; `test/vm/windows/Vagrantfile` | every Windows check module's lifecycle and a full image build end to end |
| Real Windows 11 / Server 2022, practice rounds | `lab/proxmox/` scripts (Proxmox cluster; run by hand, not in CI) | images built from tools and scenario CDs, booted from the snapshot, Start round pressed, a hardening script played, the score and the coach debug view collected. Evidence is the lab scripts and git history; the per-round results files are not in git |
| Real FreeBSD | none recorded | `bluefire selftest` exists for FreeBSD but no run on a real FreeBSD machine is recorded here |

CI (`.github/workflows/ci.yml`) runs the unit layer (`make test`), the fuzzer, the Linux container harness for six bases and the real-Windows job on every push and pull request (jobs `test`, `linux-targets`, `windows`). The `test` job also checks that `schema/scenario.schema.json` and `docs/CHECKS.md` are current (`make docs` then `git diff --exit-code`), that `gofmt` is clean, that the vendored modules build offline, and cross-compiles for Linux, Windows and FreeBSD.

The doc goldens in `internal/docs/testdata` are pinned to LF by `.gitattributes`, so `internal/docs` passes on Windows checkouts with `core.autocrlf=true`.

The lifecycle harness (`internal/check/harness.go`) runs, for every fixture of
every type:

```
scored:   Inject → Check=Fail → Fix   → Check=Pass → Revert → Revert → machine identical to before
penalty:  Inject → Check=Pass → Break → Check=Fail → Restore → Check=Pass → Revert → Revert → identical
```

It rebuilds the module from sealed parameters between Inject and Check, exactly
as the engine does, so a module that hides state in struct fields fails.

## Why the containers are not privileged

The test containers boot systemd with `--cap-add SYS_ADMIN --cap-add NET_ADMIN`
but without `--privileged`. `/proc/sys` therefore stays read-only: a test can
never change kernel settings on the machine running the tests. The cost is
that `sysctl.setting` is verified in containers through the configuration
files only; the running-kernel half is exercised in the QEMU run.

The containers have no desktop. The Dockerfile creates empty LightDM/X11
config files and installs `dconf-cli`, so display-manager and dconf checks run
against real tools but not against a real desktop session.

## Results recorded for this release

The Linux, Wine and Windows Server 2022 rows are from the last full run (2026-11-28, 89 check types then; the catalog now has 121, so selftest runs more fixtures on a fresh run). The raw logs were in `test/out/final/*.log`, which is not committed (`/test/out/` is in `.gitignore`).

| Target | Where | Module lifecycle (`selftest`) | End-to-end scenario |
|---|---|---|---|
| Ubuntu 22.04 | container | 81 passed, 0 failed, 2 skipped | `ubuntu2204-easy`: 0 → 66/66 → 61 after stopping ssh |
| Ubuntu 24.04 | container | 81 / 0 / 2 | `ubuntu2404-medium`: 0 → 126/126 → 122 after stopping apache2 |
| Debian 12 | container | 81 / 0 / 2 | `debian12-hard`: 0 → 144/144 → 138 after stopping smbd |
| Debian 12 | **QEMU/KVM virtual machine** | 81 / 0 / 2 (live kernel settings writable) | `debian12-hard`: 0 → 144/144; after a reboot the engine restarted by itself, still 144, no tamper notices; 138 after stopping smbd |
| Debian 13 | container | 81 / 0 / 2 | `debian12-hard`: 0 → 144/144 → 138 |
| Linux Mint 21.3 | container | 81 / 0 / 2 | `mint21-ssh-medium`: 0 → 114/114 → 109 after stopping ssh |
| Linux Mint 22 | container (see note) | 81 / 0 / 2 | `mint22-ftp-hard`: 0 → 161/161 → 155 after stopping vsftpd |
| Windows registry checks | Wine | 11 passed, 0 failed | not applicable |
| Windows Server 2022 | GitHub Actions runner (real Windows) | 45 passed, 0 failed, 2 skipped | `windows11-easy`: service running, 0 → 75/75 → 70 after demoting an administrator; 70 after a service restart |
| Windows 11, Server 2022 (incl. domain controllers) | Proxmox VMs, practice rounds | no selftest log recorded | built and played from 2026-12-10 on; per-round scores are kept by the lab scripts (not in git), so no score is recorded here and not every scenario is known to have reached full marks |
| Windows 10, Server 2019 | not run | not run | not run (fake-host tests only) |
| FreeBSD 15 | not run | not run | not run: fake-host lifecycle of every FreeBSD fixture and `freebsd15-easy` end to end on the fake (0 → full marks → penalty) only |

The two skipped fixtures are `package.outdated` and `browser.not_snap`.
Scoreboard and coverage (`test/docker/m5.sh`, Ubuntu 22.04): image reports as
its team, coverage of the reference script is 14 of 14, the board follows the
score, and the image keeps scoring with the scoreboard stopped.

Notes:

* The community container image used for Mint 22 (`linuxmintd/mint22-amd64`)
  identifies itself as Ubuntu 24.04 in `/etc/os-release`. Treat Mint 22 as
  verified only as far as that image is Mint; Mint 21.3 identifies correctly.
* The last code change (clearing systemd's start-rate counter before a service
  restart) was made after the other targets' final run and was re-run on
  Mint 22, the target that exposed it, plus the unit tests.
* Bugs these real-system runs found and that are now fixed: a readable state
  file, a symlinked config file being replaced by a regular file, a locked
  (you) account when the build creates it, the dconf helper inheriting root's
  session, a firewall revert that left the live firewall on, and systemd's
  start-rate limit failing a build with several vsftpd settings.

## What has not been verified, and why

* **Windows beyond Windows 11 and Server 2022.** The CI `windows` job runs on a real Windows
  Server 2022 machine: `bluefire selftest` (all 45 Windows module lifecycles)
  and `test/windows/e2e.ps1` (a full build of `windows11-easy`, the engine as
  a Windows service, clean score, fix script, penalty, service restart).
  Those first real runs found five defects, now fixed: uninstall-command
  quoting, starting a service that is already running, stopping one that is
  still starting, a folder permission change that stopped the engine service
  from starting, and service registration quoting. Windows 11
  and Server 2022 images (many scenarios, including domain controllers) have since
  been built and played in practice rounds on Proxmox VMs, which exercises
  booting a built image and the start gate (see the results table).
  **Not** run on real machines, as far as this repo records: Windows 10, Server
  2019, the `winserver2022-medium` scenario (needs IIS and FTP
  installed), and desktop notifications (toast, sound). Also unverified: where Windows puts the profile of
  an account that Bluefire created and gave files to before its first logon.
* **Desktop sessions.** Notifications (`notify-send`), sounds and the desktop
  shortcut were not seen on a real desktop. dconf checks were verified with
  the real `dconf` tool in a container, not in a logged-in GNOME/Cinnamon session.
* **`package.outdated` and `browser.not_snap`** run only on the fake host: the
  first needs an old package version in a local cache, the second a base image
  that ships the Firefox snap.
* **ARM.** x86-64 only (the inert preload library is an x86-64 object).

* **FreeBSD.** `host.FreeBSD` (pw, sysrc/service, pkg, sysctl, kldstat, chflags), the
  engine's rc.d script, its clock and `lab/proxmox/freebsd/run-freebsd.sh` have only been
  compiled and vetted (`GOOS=freebsd`) and tested on the in-memory FreeBSD fake; this repo records no run on a real FreeBSD machine (the Proxmox lab has a FreeBSD template and build script, but no result is recorded).
  Run `bluefire selftest` in a FreeBSD 15 VM before trusting a FreeBSD image. Desktop
  notifications are not implemented on FreeBSD (the engine stays silent).

## Known limits found in review (not fixed)

* Windows boot identity (`BootTime`) may be wrong under Fast Startup or after a
  clock step, which would mis-count running time or raise a false notice.
* `win.defender realtime` depends on tamper protection being off in the base
  image, and Windows may turn real-time protection back on by itself.
* Uninstalling a non-MSI Windows program through its `UninstallString` may fail
  on quoting; MSI products and Windows features are handled.
* On Windows, password checks test a logon. With a lockout threshold set, the
  engine's own probes can lock a still-weak account; the check then reports
  Unknown (no points move) until the lockout expires.
* `revert` purges packages a check installed but not the dependencies apt
  pulled in with them. Reverting a snapshot is the reliable way back.
* Some checks accept only the usual form of a fix: `apache.directory_listing`
  does not recognise `a2dismod autoindex`; the Windows registry presets do not
  see a setting applied only through Group Policy; `firewall.ufw_required_rule`
  wants an allow or limit rule naming the port itself.
* A competitor with root who deletes both the engine's state file and its
  anchor resets fines and notices without a local trace.
