# Bluefire

Bluefire turns a clean virtual machine into a scored cyber-defense practice
image, in the style of a competition round. It plants vulnerabilities, writes
a scenario README and forensics questions, and installs a local scoring engine
that awards points for fixes and takes points away for breaking things that
must keep working.

It is for coaches and students running a practice lab. It works with no
internet connection. It is not affiliated with any competition.

> **Warning.** `bluefire build --apply` weakens the machine it runs on, on
> purpose. Only ever run it inside a disposable virtual machine. Bluefire
> refuses to build unless a marker file exists (step 4 below), so it cannot
> happen by accident on a real computer.

## Contents

1. [What you need](#1-what-you-need)
2. [Build the tools](#2-build-the-tools)
3. [Pick or write a scenario](#3-pick-or-write-a-scenario)
4. [Turn a VM into a practice image](#4-turn-a-vm-into-a-practice-image)
5. [Run a practice round](#5-run-a-practice-round)
6. [Coach tools: answer key, debug view, coverage](#6-coach-tools)
7. [LAN scoreboard](#7-lan-scoreboard-optional)
8. [Working fully offline](#8-working-fully-offline)
9. [Writing your own scenario](#9-writing-your-own-scenario)
10. [Undo a build](#10-undo-a-build)
11. [Troubleshooting](#11-troubleshooting)
12. [What is tested and what is not](#12-what-is-tested-and-what-is-not)

## 1. What you need

| | |
|---|---|
| A computer to build the tools on | Linux, macOS or Windows with [Go](https://go.dev/dl/) 1.27 or newer (`go.mod` says `go 1.27.4`) and `make` |
| A hypervisor | VirtualBox, VMware, Hyper-V, QEMU/KVM, Proxmox, anything that can snapshot or export a VM |
| A freshly installed guest VM | Ubuntu 22.04 / 24.04, Linux Mint 21.x / 22.x, Debian 12 / 13, FreeBSD 15, Windows 10 / 11, or Windows Server 2019 / 2022 (x86-64). [Section 12](#12-what-is-tested-and-what-is-not) says which of these have been run on real machines. |

Create one normal administrator account in the guest during installation.
That account is the "(you)" account competitors log in as; Bluefire never
changes its password.

## 2. Build the tools

```bash
git clone https://github.com/IRIT-able/bluefire.git
cd bluefire
make build
```

That produces six files, one pair per guest type. Every dependency is already
in `vendor/`, so this works with no network connection.

```
dist/linux/bluefire            dist/windows/bluefire.exe        dist/freebsd/bluefire
dist/linux/bluefire-engine     dist/windows/bluefire-engine.exe dist/freebsd/bluefire-engine
```

`make linux`, `make windows` and `make freebsd` build one set each. The
binaries are static and cross-compiled, so any build machine makes all three.
`bluefire` is the tool you use. `bluefire-engine` is the scoring service that
ends up on each image. Keep the two side by side.

Optional: run the test suite (`go vet` for Linux, Windows and FreeBSD, then
all unit, golden and end-to-end tests).

```bash
make test
```

## 3. Pick or write a scenario

A scenario is one YAML file: who the authorized users are, which services are
required, and which checks to plant. 29 ready-made ones are included in
`scenarios/`:

```bash
dist/linux/bluefire examples          # list them (add --out DIR to copy them out)
```

```
debian12-hard.yaml              debian          hard    42 checks, max 144
freebsd15-easy.yaml             freebsd         easy    19 checks, max  56
mint21-ssh-medium.yaml          mint            medium  39 checks, max 114
mint22-ftp-hard.yaml            mint            hard    43 checks, max 161
ubuntu2204-easy.yaml            ubuntu          easy    21 checks, max  66
ubuntu2404-medium.yaml          ubuntu          medium  44 checks, max 126
windows11-design-hard.yaml      windows         hard    69 checks, max 230
windows11-dispatch-hard.yaml    windows         hard    64 checks, max 220
windows11-easy.yaml             windows         easy    24 checks, max  75
windows11-school-hard.yaml      windows         hard    68 checks, max 222
windows11-shelter-hard.yaml     windows         hard    60 checks, max 206
windows11-survey-hard.yaml      windows         hard    51 checks, max 184
windows11-tax-hard.yaml         windows         hard    64 checks, max 209
winserver2022-backup-hard.yaml  windows-server  hard    67 checks, max 218
winserver2022-clinic-hard.yaml  windows-server  hard    70 checks, max 220
winserver2022-dc-hard.yaml      windows-server  hard    73 checks, max 229
winserver2022-dc2-hard.yaml     windows-server  hard    61 checks, max 187
winserver2022-devweb-hard.yaml  windows-server  hard    64 checks, max 216
winserver2022-files-hard.yaml   windows-server  hard    68 checks, max 218
winserver2022-ftp-hard.yaml     windows-server  hard    64 checks, max 224
winserver2022-media-hard.yaml   windows-server  hard    70 checks, max 219
winserver2022-medium.yaml       windows-server  medium  37 checks, max 124
winserver2022-mixed-hard.yaml   windows-server  hard    94 checks, max 313
winserver2022-netops-hard.yaml  windows-server  hard    65 checks, max 217
winserver2022-office-hard.yaml  windows-server  hard    68 checks, max 219
winserver2022-print-hard.yaml   windows-server  hard    69 checks, max 223
winserver2022-relay-hard.yaml   windows-server  hard    75 checks, max 230
winserver2022-state-hard.yaml   windows-server  hard    67 checks, max 214
winserver2022-web-hard.yaml     windows-server  hard    62 checks, max 211
```

`bluefire examples` also prints each scenario's company name. By target: 5 Linux
(Ubuntu 22.04 and 24.04, Mint 21 and 22, Debian 12), 1 FreeBSD 15, 7 Windows 11 and
16 Windows Server 2022 (two of those are domain controllers).

They are in the `scenarios/` folder. **Open the one you want and change
`you: {name: ...}` to the account name you created in your VM.**

Check a scenario and see exactly what a build would do, without touching
anything:

```bash
dist/linux/bluefire validate scenarios/ubuntu2204-easy.yaml
dist/linux/bluefire plan scenarios/ubuntu2204-easy.yaml --seed 7
```

`--seed` is any number you choose. The same scenario and seed always produce
the same image. A different seed changes which optional checks are picked,
the planted user names, ports, file names and values, so one scenario gives
you many different practice rounds. Write the seed down: you need it for the
answer key.

To edit a scenario visually instead of in a text editor:

```bash
dist/linux/bluefire ui
```

Then open <http://127.0.0.1:8642>. The page validates as you type, previews
the README and answer key, and imports and exports YAML. It only listens on
your own computer and your work is saved automatically.

## 4. Turn a VM into a practice image

Take a snapshot of the clean VM first, so you can reuse it for other scenarios.

### Linux guest

Copy three files into the VM (shared folder, USB stick or `scp`):
`dist/linux/bluefire`, `dist/linux/bluefire-engine` and your scenario file.
Then, in a terminal inside the VM:

```bash
sudo touch /etc/bluefire-practice-vm
```

That file is your statement that this machine is disposable. Without it
Bluefire will not build.

```bash
echo 'choose-a-long-coach-passphrase' > /dev/shm/pass
```

The passphrase unlocks the coach's debug view later. Putting it in a file
keeps it out of the shell history; the build deletes the file.

```bash
chmod +x bluefire bluefire-engine
sudo ./bluefire build ubuntu2204-easy.yaml --seed 7 --apply --debug-pass-file /dev/shm/pass
```

The build:

1. checks the scenario and prints the plan;
2. creates the accounts the README lists and plants every vulnerability;
3. verifies that the image starts at exactly 0 points with no penalties (if
   not, it undoes everything and tells you why);
4. puts `README.html`, the forensics question files and a Score Report
   shortcut on the desktop;
5. installs the scoring engine, set to start at the next boot;
6. deletes the scenario file, itself, shell histories and the log entries the
   build produced, so the image does not give away its own answers.

Then finish up:

```bash
unset HISTFILE
sudo poweroff
```

`unset HISTFILE` stops your shell from writing the build command back into
the history file when it exits. After the VM is off, snapshot or export it.
That is your practice image. The round clock starts when someone boots it.

### FreeBSD guest

Same steps as Linux, with the FreeBSD binaries from `dist/freebsd/` (built by
`make freebsd`) and a FreeBSD scenario (`target: {os: freebsd, ...}`, for
example `freebsd15-easy.yaml`). Install the guest with a desktop (the ready-made
scenario assumes Xfce) and make sure `sudo` or `doas` and `pkg` work. Then, as
root in the VM (the marker file is the same as on Linux):

```sh
touch /etc/bluefire-practice-vm
mkdir -p /root/bf && cd /root/bf        # with bluefire, bluefire-engine and the scenario in it
echo 'choose-a-long-coach-passphrase' > /tmp/pass
chmod +x bluefire bluefire-engine
./bluefire build freebsd15-easy.yaml --seed 7 --apply --debug-pass-file /tmp/pass
```

FreeBSD has no `/dev/shm`, so the passphrase file above is on disk until the
build deletes it (mount a `tmpfs` and put it there if you want it kept in
memory). The engine is installed as the rc.d service `bluefire_engine` and starts at the next
boot. For an offline build put the packages the scenario installs as `.pkg` files
in a folder and set `packages: {pkg_cache: ./pkgs}` ([section 8](#8-working-fully-offline)).
Desktop notifications are not implemented on FreeBSD: the Score Report on the
desktop and the page at <http://127.0.0.1:8640/> still work. See
[section 12](#12-what-is-tested-and-what-is-not) before trusting a FreeBSD image.

### Windows guest

Copy `dist\windows\bluefire.exe`, `dist\windows\bluefire-engine.exe` and the
scenario into a folder such as `C:\bf`. Open PowerShell **as Administrator**:

```powershell
New-Item -ItemType File C:\bluefire-practice-vm
Set-Content C:\bf\pass.txt 'choose-a-long-coach-passphrase'
cd C:\bf
.\bluefire.exe build windows11-easy.yaml --seed 7 --apply --debug-pass-file C:\bf\pass.txt
```

Windows cannot delete a program while it is running, so delete
`C:\bf\bluefire.exe` yourself afterwards, then shut down and snapshot.

Notes for Windows images:

* For the Microsoft Defender checks, turn **Tamper Protection off** in the
  clean VM before building (Windows Security → Virus & threat protection
  settings). Windows does not let a program turn it off.
* Installing extra programs needs installers in an `msi_cache` folder (see
  [section 8](#8-working-fully-offline)). Windows features need nothing.
* Every Windows build also tries to install Google Chrome (an installer named
  `Google Chrome` in `msi_cache`) and make it the default browser for all
  accounts; if it cannot, the log says so and the image keeps Edge.
* Domain controller scenarios (`domain:` is set, for example
  `winserver2022-dc-hard.yaml`): promote the clean Server to the first domain
  controller of that domain yourself, then build. `bluefire build` does not
  promote the machine; the scripts in `lab/proxmox/` do it for their own VMs.
* [Section 12](#12-what-is-tested-and-what-is-not) says which Windows versions
  have been run on real machines (Windows 11 and Server 2022) and which have not
  (Windows 10, Server 2019).

### Before you hand the image out

Three things the build cannot do for you:

* the shell history of the session you built from (`unset HISTFILE` on Linux);
* a package cache folder stored on the image's own disk: it names every
  planted package, so remove it;
* on Windows, the `bluefire.exe` you ran.

## 5. Run a practice round

Give each team a copy of the image. When they boot it and log in:

* **README** on the desktop tells them the scenario, the authorized users and
  administrators, required services and tasks. On harder scenarios some
  requirements are only in the story text, so they have to read carefully.
* **Forensics Question** files on the desktop: laid out like the real CyberPatriot
  ones (an example block, a ruler, then the scored question). They type the answer in
  place of `<Type Answer Here>` below the ruler and save. Only the last answer line
  below the ruler counts.
* With `engine: {start_button: true}` in the scenario (Windows), logging in opens a
  full-screen page instead of the desktop: "Preparing your image" while the first
  scoring pass runs, then a **Start round** button. The round clock starts when
  they press it, so nobody gets a head start; Alt+F4 then closes the page.
* **Score Report** on the desktop shows points, penalties, "x out of y scored
  vulnerabilities found", round time, time remaining (with `time_limit`) and
  when it was last updated. It refreshes every 30 seconds.
* With `engine: {time_limit: 90}` (minutes) the score freezes when time runs
  out: later fixes and breaks change nothing, the report and the Start page say
  "Time is up" with the final score, and notifications warn at 30 and 5 minutes
  left. With `start_button` the limit counts from Start round. A pass only
  notices time is up when it runs, so the score can stop up to one scoring
  interval early.
* Opening <http://127.0.0.1:8640/> inside the image has a **Score now** button.
  A team ID box appears only if the scenario sets `engine.team_id`
  (`off` is the default: solo practice is never asked for one; `optional` adds
  the box; `required` asks on the Start page and refuses Start round until the ID
  matches `engine.team_format`, default `^[0-9]{2}-[0-9]{4}$`; it needs
  `start_button: true`). A configured `scoreboard` implies `optional`, because
  the scoreboard needs a team to report under.
* Desktop notifications announce points gained and lost (sounds are optional,
  set `engine.sounds: true` in the scenario). On Windows the notification is a
  toast shown in the logged-on user's session (with the sound if enabled); if
  that is not possible it falls back to a `msg.exe` popup.

Scoring rules competitors should know:

* Points are awarded while a fix stays in place. Undo the fix and the points
  go away again.
* Penalties apply while something required is broken: a critical service
  stopped or disabled, an authorized user deleted, required software removed,
  a business file deleted, their own account locked. Fix it and the penalty
  is removed.
* Some checks only score after another one passes, and some are part of a
  group that gives partial credit.
* Removing evidence before answering the forensics question that depends on
  it can cost a one-time penalty.
* Stopping or tampering with the scoring engine, setting the clock back, or
  reverting a snapshot is recorded and shown to the coach.

## 6. Coach tools

### Answer key

Run this on your own computer, with the same scenario file and seed you built
with. The key is never stored on the image.

```bash
dist/linux/bluefire key scenarios/ubuntu2204-easy.yaml --seed 7 --format html > answer-key.html
```

It lists every check, its points, how to fix it, the accepted forensics
answers and the values the seed chose. Planted "malware" is labelled
`INERT TRAINING ARTIFACT` with an explanation of why it is harmless.

To see the README competitors get:

```bash
dist/linux/bluefire readme scenarios/ubuntu2204-easy.yaml --seed 7 --format html > readme.html
```

### Debug view on a running image

Open <http://127.0.0.1:8640/debug> inside the image and enter the passphrase
you chose at build time. It shows every check, whether it currently passes,
the evidence, and the full log of scoring events. After five wrong
passphrases it locks for five minutes.

### Test a hardening script (coverage mode)

Copy `bluefire` back onto a built image along with your script, then:

```bash
sudo ./bluefire coverage --script ./my-hardening.sh --debug-pass 'your-passphrase' --html coverage.html
```

```
Coverage of my-hardening.sh on "Pinecrest Veterinary Clinic Front Desk"
  fixed 11 of 14 scored checks (78%), missed 3, broke 1 required item(s)
  score 0 → 44 of 66
```

Below that it lists every check: what the script broke first, then what it
missed (with the current state and how to fix it), then what it fixed.
Revert the VM to its snapshot before each run. Sample scripts are in
`test/fix/`.

## 7. LAN scoreboard (optional)

On one machine in the lab:

```bash
dist/linux/bluefire scoreboard --key 'pick-a-round-key' --minutes 240
```

It prints its address, for example `http://0.0.0.0:8650/` (`--port` and `--listen` change it;
`--data FILE` keeps the round across restarts). Open that from any
machine on the lab network to see teams, images, scores, a timeline graph and
the round timer. Scores freeze when the timer runs out.

Add the scoreboard to each scenario **before** you build the images, using
the scoreboard machine's lab address and the same key:

```yaml
engine:
  scoreboard: {url: "http://10.0.0.5:8650", round_key: "pick-a-round-key"}
```

Each team then enters a team ID at <http://127.0.0.1:8640/> inside their
image (or on the Start page with `team_id: required`). Images keep scoring normally if the scoreboard is unreachable.

## 8. Working fully offline

Building the tools, building images and scoring never need the internet.
The one thing that can is installing packages a scenario plants (for example
`hydra` or `vsftpd`), because by default that uses the guest's package
manager.

To make that offline too, collect the packages once on a networked machine
running the **same release** as your guest:

```bash
mkdir debs
sudo apt-get update
sudo apt-get install --download-only -y -o Dir::Cache::archives="$PWD/debs" hydra vsftpd nmap
```

Copy the `debs` folder next to the scenario in the guest and add this to the
scenario:

```yaml
packages: {deb_cache: ./debs}
```

Bluefire then installs only from that folder and never contacts a repository.
Delete the folder from the guest after the build. For Windows, use
`packages: {msi_cache: ./installers}` with `.msi` (or silent `.exe`)
installers named after the program. For FreeBSD use `packages: {pkg_cache: ./pkgs}`
with a folder of `.pkg` files; pkg then installs only from it.

`bluefire plan` shows which packages a scenario will install.

## 9. Writing your own scenario

The quickest way is `bluefire ui`: load an example, change it, export.
By hand, a minimal scenario looks like this:

```yaml
bluefire: 1
id: my-first-image
name: Riverside Clinic Front Desk
target: {os: ubuntu, versions: ["22.04"]}
difficulty: easy            # easy | medium | hard (hard hides requirements in the story)
seed: 1

you: {name: alex}           # the account competitors log in as
users:
  admins:
    - {name: priya, password: "Maple#Harbor42"}
  standard: [sam, lee]
services:
  critical: [ssh]           # must keep running; penalty if stopped
software:
  authorized_tools: [nmap]  # must stay installed

vars:
  intruder: {username: true}            # the seed picks a name; use it as ${intruder}

checks:
  - {id: rm-intruder, type: user.unauthorized, points: 5, params: {user: "${intruder}"}}
  - {id: ssh-root, type: ssh.setting, points: 5, params: {key: PermitRootLogin, expect: "no", plant: "yes"}}
  - {id: fw-on, type: firewall.ufw_enabled, points: 5}
  - {id: rm-tool, type: package.prohibited, points: 4, params: {package: hydra}}
```

Things worth knowing:

* Penalty checks for the people, services and software you list are generated
  automatically. You do not write them.
* `bluefire types` lists all 121 check types (68 for Linux, 64 for Windows, 43 for
  FreeBSD; many work on more than one); [docs/CHECKS.md](docs/CHECKS.md)
  documents every parameter.
* The validator reports every problem at once with file, line and column, and
  catches contradictions (for example a scored removal of a service you
  listed as critical, or two checks that would pay for the same fix).
* Other features: `requires` (only scores after another check), `groups`
  (partial credit), `pools` (the seed picks N of M checks), `after` with
  `early_penalty` (ordering hints for forensics). The ready-made scenarios
  use all of them and are the best reference.
* The full format is in [docs/DESIGN.md](docs/DESIGN.md) and
  [schema/scenario.schema.json](schema/scenario.schema.json).

## 10. Undo a build

Reverting the VM to its clean snapshot is the reliable way. If you have no
snapshot, copy `bluefire` back onto the image and run:

```bash
sudo ./bluefire revert
```

It removes the engine and undoes each check. Packages that were pulled in as
dependencies are not removed.

## 11. Troubleshooting

| Problem | What to do |
|---|---|
| `refusing to build: /etc/bluefire-practice-vm does not exist` (Windows: `C:\bluefire-practice-vm`) | Working as designed. Create that file, but only inside a disposable VM. |
| `scenario targets X but this machine runs Y` | Use the build for the guest's own OS (`dist/linux`, `dist/freebsd` or `dist/windows`) and a scenario whose `target.os` matches. |
| `cannot read the engine binary` | Put `bluefire-engine` next to `bluefire`, or pass `--engine PATH`. |
| Build stops with `inject failed` on a package | The guest could not download it. Give the VM network access for the build, or use a package cache ([section 8](#8-working-fully-offline)). Everything applied so far is undone automatically. |
| `the built image would not start in the expected state` | A check could not be planted on this base image (the message says which and why). Remove that check or fix the base image. Nothing is left behind. |
| Score Report missing after the build | The engine starts at the next boot. Reboot, or build with `--start` to start it immediately. |
| A fix does not score | Open the debug view ([section 6](#6-coach-tools)): the evidence column says exactly what the engine sees. |
| The report shows a "notice for your coach" | Tamper indicators: engine stopped, clock changed, time jump (often a snapshot revert), score file deleted or edited. They never change the score by themselves. |
| Scoreboard says `bad signature` | The round key in the scenario and the one given to `bluefire scoreboard --key` differ. |

## 12. What is tested and what is not

Full detail is in [docs/TESTING.md](docs/TESTING.md). In short:

* **Linux: tested on real systems.** Every Linux check module's full
  lifecycle (plant, detect, fix, detect, undo) and an end-to-end
  build → 0 points → fix script → full marks → penalty run pass on
  Ubuntu 22.04 and 24.04, Debian 12 and 13, and Linux Mint 21.3 in
  containers, and on Debian 12 in a real virtual machine including a reboot.
  The container image used for Mint 22 identifies itself as Ubuntu 24.04, so
  Mint 22 is only confirmed that far.
* **Windows: Windows 11 and Windows Server 2022 are tested on real machines.**
  In CI, on a real Windows Server 2022 machine, every Windows check module's
  lifecycle passes and a full image build passes end to end: build
  `windows11-easy`, scoring service installed and running, clean score 0,
  reference fix script to 75/75, penalty when an authorized administrator is
  demoted, score kept across a service restart. Beyond CI, Windows 11 and Server
  2022 images (including the domain controller scenarios) are built and played
  as practice rounds on a Proxmox cluster (`lab/proxmox/`): build from a tools CD,
  boot from the snapshot, Start round, play with a hardening script, read the
  score. That is where most of the Windows 11 and Server 2022 scenarios were
  tuned; not every scenario has been played to a recorded full score.
  **Not** verified on real hardware: Windows 10, Server 2019, desktop toasts
  and sounds on a real desktop session. Try your first image of any other
  version in a throwaway VM; a Vagrantfile is in `test/vm/windows/`.
* **FreeBSD 15: written and tested on the in-memory fake only.** Every FreeBSD
  check fixture and `freebsd15-easy` build, fix and penalty run pass on the fake
  host, and the FreeBSD code is built and vetted with `GOOS=freebsd`. The repo
  has a FreeBSD practice-VM template and build script for the Proxmox lab, but
  records no `bluefire selftest` or end-to-end run on a real FreeBSD machine.
  Run `bluefire selftest` in a throwaway FreeBSD 15 VM before relying on it.
* **Desktop behaviour** (notifications, sounds, the shortcut) is not recorded as
  seen on a real desktop session on any target.
* The tamper resistance is deliberate obfuscation plus integrity checks, not
  DRM. Someone determined, with root on the image, can still work out what is
  being checked. See the threat model in [docs/DESIGN.md](docs/DESIGN.md).

## More documentation

* [docs/DESIGN.md](docs/DESIGN.md): architecture, scenario format, scoring rules, tamper model
* [docs/DECISIONS.md](docs/DECISIONS.md): every design decision and deviation, with reasons
* [docs/CHECKS.md](docs/CHECKS.md): the check catalog
* [docs/NEW_CHECK.md](docs/NEW_CHECK.md): write a new check in 15 minutes
* [docs/TESTING.md](docs/TESTING.md): the test harness and its results
* [CONTRIBUTING.md](CONTRIBUTING.md)

## Licence

MIT. Bluefire was written from scratch. It contains no code from Dark-Blue or
from any competition's scoring client.
