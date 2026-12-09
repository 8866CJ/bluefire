# To do

Planned work, roughly in priority order within each section. Everything planted must stay inert (a stand-in that
does nothing harmful) and be removed by `bluefire revert`, like the existing `win.*` backdoor checks. The goal of
the sections marked "realism" is a practice round that feels like a real CyberPatriot round, without copying
CyberPatriot's name, branding or images (Bluefire is not affiliated with any competition).

## Done (2026-12-08), still to verify on a practice VM

- [x] `program.outdated` (Windows): old app installed from `msi_cache`, scored when upgraded; README names the app.
      Installers in `installers/`: 7-Zip 19.00, Notepad++ 7.9.5, Firefox ESR 102.15, VLC 3.0.11.
- [x] Inert backdoors: `win.service_backdoor`, `win.ifeo_debugger`, `win.renamed_tool` (noop.exe in System32),
      `win.listener` (PowerShell TcpListener on a port).
- [x] Game folders (`file.prohibited` under `C:\Games\…` and `C:\Program Files\…`), VLC as required software,
      seeded names (`vars: pick_from`) in the four `*-hard` Windows scenarios.
- [x] Unknown on a policy read error (not-fixed only for ErrNotExist, D39); `msi_cache` installers found case-insensitively.
- [x] Engine: start gate (`engine.start_button`), per-pass query cache, slow pass is not an engine stop.
- [ ] Verify on a VM: silent installs of all four installers during the build; Defender lets noop.exe into System32;
      the listener task starts at boot; Firefox ESR -> release upgrade is seen by `program.outdated`
      (two Firefox entries in Add/Remove Programs?).

## Realism: round mechanics

- [x] **Time limit is enforced.** `time_limit` is only shown today. At the limit: stop awarding new points (the score
      freezes as it was), show "time is up" on the report and the start page, notify at 30 and 5 minutes left.
- [x] **Solo practice stays the default.** Everything team-related below is opt-in per scenario or per round, e.g.
      `engine: {team_id: off | optional | required}` (default `off`: no team box, no scoreboard, just Start round and
      the clock). A solo run must never be blocked or nagged by team features.
- [x] **Team ID before Start (opt-in, `team_id: required`).** The start page asks for the team ID and will not start
      the round without one. Validate a format (e.g. `NN-NNNN`) configurable per round. `optional` = today's box.
- [ ] **Several images, one round (opt-in).** A round = 2-3 images (Windows, Server, Linux) for one team with one
      shared clock: the LAN scoreboard sums them per team and starts every image's clock from one Start. Solo
      equivalent: each image stands alone with its own Start, as now.
- [ ] **Score report like a competition's:** "x out of y scored vulnerabilities", penalties listed, time remaining,
      last-update time, and a "connection to scoreboard" line; nothing about unfound items until found (as now).
- [x] **Windows gain/loss notifications** as toast + sound (Linux has sounds; Windows only `msg.exe` popups today).
- [ ] **Scoring cadence** about every minute on every OS (Windows 11 now ~30 s per pass); measure Server 2022.
- [x] **Image runs on unknown hardware** (D38): a team's VM may get a different MAC/disk serial/clock; avoid false
      tamper flags after import, but keep snapshot-revert and clock-change detection.

## Realism: a "lived-in" image (noise that must NOT be touched)

- [ ] **Business data and user files** in every profile (documents, spreadsheets, PDFs, photos of work, browser
      bookmarks), so careless deletion costs points (`file.required` from a seeded pool, several per user).
- [ ] **Legitimate software with an odd look**: unsigned in-house tools, portable apps in `C:\Tools`, vendor
      services, scheduled tasks of real updaters (Google, Adobe, Zoom) that must stay - penalties if removed.
- [ ] **Users that look suspicious but are authorized** (e.g. `backup_svc`, `scanner`) and listed in the README.
- [ ] **Previous logons and history**: several profiles that have logged on, recent files, event-log entries,
      so forensics and "who did this" questions have real evidence.
- [ ] **Random installed apps** from a pool per seed (business apps, browsers, PDF readers), some README-required,
      some unmentioned; needs more installers in `msi_cache` and an unscored "just install it" plant.

## Realism: more Windows vulnerability types

- [ ] **Accounts:** password never expires / user cannot change password; user hidden from the sign-in screen
      (`SpecialAccounts\UserList`); unauthorized members of Remote Desktop Users, Backup Operators, Power Users,
      Event Log Readers; a nested group that makes a user an admin; built-in Administrator renamed but enabled.
- [ ] **User rights assignment** (`win.user_right`): Everyone/Guests in "Access this computer from the network",
      Users with "Debug programs", "Act as part of the operating system", "Take ownership", "Load device drivers".
- [ ] **Local Group Policy instead of raw registry**: plant settings through `Registry.pol` so they look like policy
      and survive `gpupdate`, and score the effective value (realistic for hardening scripts that only edit registry).
- [ ] **Firewall rules** (`win.firewall_rule`): inbound allow rules for Telnet/VNC/odd ports or a removed program;
      "allow all" rules; the firewall service disabled.
- [ ] **hosts file** entries that redirect update or security sites.
- [ ] **Defender**: exclusions (path/extension/process, by policy and by preference), PUA protection off, signature
      updates off, scheduled scan disabled, Tamper Protection guidance.
- [ ] **More malware/persistence (inert):** Winlogon `Userinit`/`Shell` additions, `AppInit_DLLs`, PowerShell profile
      backdoor (`profile.ps1`), a malicious browser extension (Chrome/Edge/Firefox policy-forced), BITS job, COM
      hijack, a startup shortcut that relaunches a "keylogger", a backdoor local admin re-created by a task.
- [ ] **Hacking tools as installed programs** (Wireshark, Nmap, Cain, John, Hashcat, CCleaner, uTorrent, TeamViewer,
      AnyDesk) from `msi_cache`, some README-authorized (must stay) - the classic "is this tool allowed?" judgement.
- [ ] **Media and data in odd places**: hidden folders, alternate data streams, files renamed to `.dll`/`.dat`,
      archives containing media, files in other users' profiles and `C:\Users\Public`.
- [ ] **Application security settings**: browser (saved passwords, pop-ups, SmartScreen/Safe Browsing, insecure
      homepage, outdated plugins), Thunderbird remote content, Office/LibreOffice macro security, Adobe Reader JS,
      FileZilla/WinSCP saved passwords.
- [ ] **OS updates**: Windows Update service disabled, "defer updates" policies, metered-connection trick; score
      "updates are configured to install automatically" and, optionally, a specific KB installed.
- [ ] **Removable media / AutoPlay / SMB**: SMBv1 client, anonymous shares, `AutoShareWks`, null sessions,
      insecure printer sharing; Remote Assistance and RDP on non-default ports.

## Realism: Windows Server roles

- [ ] **Active Directory domain controller** scenario: domain users and groups (Domain Admins, Enterprise Admins,
      Schema Admins membership), AD password and lockout policy (Default Domain Policy), GPO-based settings,
      Kerberos pre-auth disabled on a user, delegation, a stale computer account, DNS zone transfers to any server.
- [ ] **IIS**: beyond directory browsing - anonymous auth where not wanted, insecure handlers, `web.config`
      `customErrors Off`, a web shell in the site root (inert), app pool identity as LocalSystem, HTTP only.
- [ ] **FTP/SMB/DNS/DHCP/Print server** settings that a README makes critical, so hardening must not break them.

## Realism: forensics questions

- [ ] More question types with automatic answers: file owner, user SID, "which user created/last modified X",
      hidden share name, port of a backdoor, process path, count of media files in a folder, alternate data stream
      content, event-log questions (who logged on at time T, which account was created), decode chains
      (base64 -> rot13, hex), hash of a file inside an archive.
- [ ] Questions whose evidence the hardening destroys (the backdoor's port, the deleted user's groups), so
      "answer forensics first" matters, with `after:` ordering penalties as today.

## Engine

- [ ] Measure scoring-pass time on Windows Server 2022 with the per-pass query cache (Windows 11: ~3m45s -> ~30 s).
- [ ] Start gate: try the Edge kiosk window on Server 2022 (Edge first-run behaviour) and on a VM without network.
- [ ] A WMI hiccup on the image (seen after a WMI subscription was removed) makes WMI-based checks Unknown, which
      keeps the old (unfixed) state for a whole pass or longer: retry a failed WMI query once within the pass, and
      show "could not check" on the coach's debug view.

## Housekeeping

- [x] Commit the four `*-hard` Windows scenarios with their `internal/docs/testdata` (`go test ./internal/docs -update`).
- [x] `go test ./...` on Windows: docs testdata comparisons fail on CRLF line endings (goldens pinned to LF).
- [ ] `installers/` is kept out of git (`.git/info/exclude`): document where to download each file (URL, version,
      SHA-256) so another machine can rebuild the same images.
