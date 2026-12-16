# To do

Planned work, roughly in priority order within each section. Everything planted must stay inert (a stand-in that
does nothing harmful) and be removed by `bluefire revert`, like the existing `win.*` backdoor checks. The goal of
the sections marked "realism" is a practice round that feels like a real CyberPatriot round, without copying
CyberPatriot's name, branding or images (Bluefire is not affiliated with any competition).

Status last reviewed 2026-12-16 against `git log`. A `[x]` item says when it landed and the commit; an
"Open:" note says what is still missing.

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
      Open: the Windows 11 and Server 2022 practice rounds on Proxmox build these images routinely, but no result
      here records these four points. One finding since: the Nmap installer cannot run silently (Npcap), so Nmap is
      planted as a portable archive in Downloads (done 2026-12-10, e8f5b5d).

## Realism: round mechanics

- [x] **Time limit is enforced.** `time_limit` is only shown today. At the limit: stop awarding new points (the score
      freezes as it was), show "time is up" on the report and the start page, notify at 30 and 5 minutes left.
- [x] **Solo practice stays the default.** Everything team-related below is opt-in per scenario or per round, e.g.
      `engine: {team_id: off | optional | required}` (default `off`: no team box, no scoreboard, just Start round and
      the clock). A solo run must never be blocked or nagged by team features.
- [x] **Team ID before Start (opt-in, `team_id: required`).** The start page asks for the team ID and will not start
      the round without one. Validate a format (e.g. `NN-NNNN`) configurable per round. `optional` = today's box.
- [ ] **Several images, one round (opt-in).**   Open: nothing started; the scoreboard still tracks one image per team. A round = 2-3 images (Windows, Server, Linux) for one team with one
      shared clock: the LAN scoreboard sums them per team and starts every image's clock from one Start. Solo
      equivalent: each image stands alone with its own Start, as now.
- [x] **Score report like a competition's (done 2026-12-08, 5f386a1):** "x out of y scored vulnerabilities", penalties listed, time remaining,
      last-update time, and a "connection to scoreboard" line (shown only when a scoreboard is configured); nothing
      about unfound items until found (as now).
- [x] **Windows gain/loss notifications** as toast + sound (Linux has sounds; Windows only `msg.exe` popups today).
- [ ] **Scoring cadence** about every minute on every OS (Windows 11 now ~30 s per pass); measure Server 2022.
      Open: not measured. A domain controller pass was seen taking over a minute (8aa160c).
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

- [ ] **Accounts** (Open for local accounts; on a domain controller done 2026-12-14, ebf7208: `win.ad_account` flags,
      `win.group_member` privileged groups): password never expires / user cannot change password; user hidden from the sign-in screen
      (`SpecialAccounts\UserList`); unauthorized members of Remote Desktop Users, Backup Operators, Power Users,
      Event Log Readers; a nested group that makes a user an admin; built-in Administrator renamed but enabled.
- [x] **User rights assignment** (`win.user_right`, done 2026-12-14, ebf7208): Everyone/Guests in "Access this computer from the network",
      Users with "Debug programs", "Act as part of the operating system", "Take ownership", "Load device drivers".
- [ ] **Local Group Policy instead of raw registry**: plant settings through `Registry.pol` so they look like policy
      and survive `gpupdate`, and score the effective value (realistic for hardening scripts that only edit registry).
- [ ] **Firewall rules** (`win.firewall_rule`; Open: only `win.firewall_profile`, a profile switched off, exists): inbound allow rules for Telnet/VNC/odd ports or a removed program;
      "allow all" rules; the firewall service disabled.
- [ ] **hosts file** entries that redirect update or security sites.
- [ ] **Defender**: exclusions (path/extension/process, by policy and by preference), PUA protection off, signature
      updates off, scheduled scan disabled, Tamper Protection guidance.
      Done: real-time and cloud protection (`win.defender`), an exclusion setting (ebf7208, 2026-12-14), a policy exclusion
      in `winserver2022-relay-hard` (da53aeb, 2026-12-16). Open: PUA, signature updates, scheduled scan.
- [ ] **More malware/persistence (inert):** Done: Winlogon `Userinit`/`Shell`, `netsh` helper DLL, `AppInit_DLLs`/`AppCert`,
      SilentProcessExit (`winserver2022-relay-hard`, da53aeb, 2026-12-16); PowerShell profile `win.ps_profile` (c8705a8);
      BITS job `win.bits_job` (81722f8, 25f2319); Chrome/Edge force-installed extension (`windows11-survey-hard`, 5a53be9);
      Run key, scheduled task, WMI subscription, startup file, IFEO, service (2026-11-28, 2026-12-08). Open: COM hijack, a
      "keylogger" shortcut, a backdoor admin re-created by a task. Original list: Winlogon `Userinit`/`Shell` additions, `AppInit_DLLs`, PowerShell profile
      backdoor (`profile.ps1`), a malicious browser extension (Chrome/Edge/Firefox policy-forced), BITS job, COM
      hijack, a startup shortcut that relaunches a "keylogger", a backdoor local admin re-created by a task.
- [ ] **Hacking tools as installed programs** (Open: `program.prohibited`/`program.required` exist and Nmap is a portable
      archive; an installer that runs Npcap, such as Wireshark, may hang a build the way Nmap did) (Wireshark, Nmap, Cain, John, Hashcat, CCleaner, uTorrent, TeamViewer,
      AnyDesk) from `msi_cache`, some README-authorized (must stay) - the classic "is this tool allowed?" judgement.
- [ ] **Media and data in odd places** (Done: alternate data stream answers, `forensics.ads`, c8705a8; Open: the rest): hidden folders, alternate data streams, files renamed to `.dll`/`.dat`,
      archives containing media, files in other users' profiles and `C:\Users\Public`.
- [ ] **Application security settings** (Done: Chrome profile settings `win.chrome_setting`, browser policy `browser.policy`,
      Office macro policies planted in `windows11-survey-hard`; Open: Thunderbird, Adobe, FileZilla/WinSCP): browser (saved passwords, pop-ups, SmartScreen/Safe Browsing, insecure
      homepage, outdated plugins), Thunderbird remote content, Office/LibreOffice macro security, Adobe Reader JS,
      FileZilla/WinSCP saved passwords.
- [ ] **OS updates** (Done: `win.local_policy_updates`, automatic updates off in `Registry.pol` and the registry, ebf7208;
      Open: service disabled, a specific KB): Windows Update service disabled, "defer updates" policies, metered-connection trick; score
      "updates are configured to install automatically" and, optionally, a specific KB installed.
- [ ] **Removable media / AutoPlay / SMB** (Done: `win.smb1`, `win.share`, `win.remote_assistance`, `win.rdp_nla`, null-session settings in
      `winserver2022-relay-hard`; Open: AutoPlay, `AutoShareWks`, printer sharing): SMBv1 client, anonymous shares, `AutoShareWks`, null sessions,
      insecure printer sharing; Remote Assistance and RDP on non-default ports.

## Realism: Windows Server roles

- [x] **Active Directory domain controller** scenario (done 2026-12-14, ebf7208: `winserver2022-dc-hard`, `-state-hard`; 2026-12-16, 27846da:
      `winserver2022-dc2-hard` with Kerberoastable user, unconstrained delegation, AdminSDHolder ACE; `win.ad_account`,
      `win.ad_spn`, `win.ad_adminsdholder`, `win.group_member`, `win.dns_zone_transfer`). Open: a stale computer account and GPO-based
      settings beyond the Default Domain policies. Original list: domain users and groups (Domain Admins, Enterprise Admins,
      Schema Admins membership), AD password and lockout policy (Default Domain Policy), GPO-based settings,
      Kerberos pre-auth disabled on a user, delegation, a stale computer account, DNS zone transfers to any server.
- [ ] **IIS** (Open: `win.iis` covers some settings, used in `winserver2022-web-hard`, `-devweb-hard`, `-media-hard`, `-ftp-hard`, `-mixed-hard`): beyond directory browsing - anonymous auth where not wanted, insecure handlers, `web.config`
      `customErrors Off`, a web shell in the site root (inert), app pool identity as LocalSystem, HTTP only.
- [x] **FTP/SMB/DNS/Print server** settings (done 2026-12-08/10, 6650cd4, 5be92b0: `winserver2022-files-hard`, `-ftp-hard`, `-print-hard`; DNS in the DC scenarios;
      Open: DHCP)  that a README makes critical, so hardening must not break them.

## Realism: forensics questions

- [ ] More question types with automatic answers (Done: base64, sha256, alternate data stream `forensics.ads`, Application
      event-log entry `forensics.eventlog`, answers kept only in the registry; Open: the rest): file owner, user SID, "which user created/last modified X",
      hidden share name, port of a backdoor, process path, count of media files in a folder, alternate data stream
      content, event-log questions (who logged on at time T, which account was created), decode chains
      (base64 -> rot13, hex), hash of a file inside an archive.
- [ ] Questions whose evidence the hardening destroys (Done: `check.AfterCleanup` keeps log evidence past the build's cleanup,
      3f4cddc; a pass reads questions last, 8aa160c; Open: use it in more scenarios) (the backdoor's port, the deleted user's groups), so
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

## Targets and platforms

- [x] **Linux practice VMs on the Proxmox pipeline** (done 2026-12-15, 4940217; Linux rounds playable, merged 552cf1a).
- [x] **FreeBSD 15 as a target** (done 2026-12-15/16: host c44ff2b, scenario format 6588429, check kinds 48bfd5a and 110800c,
      scenario `freebsd15-easy` d42cde3, `make freebsd` 77f3377, lab template and build script 32ae615, 6cad344).
      Open: no `bluefire selftest` or end-to-end run on a real FreeBSD machine is recorded; desktop notifications are not
      implemented on FreeBSD; `ipfw` has no checks; only one FreeBSD scenario (easy).
- [ ] Windows 10 and Windows Server 2019 on real machines (not run). Windows 11 and Server 2022 are played in Proxmox practice rounds.
- [ ] Desktop notifications, sounds and the desktop shortcut seen on a real desktop session (any OS).
- [ ] A FreeBSD job in CI (no hosted runner offers FreeBSD; would need a VM action).
