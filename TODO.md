# To do

Planned work, roughly in priority order. Everything planted must stay inert (a stand-in that does nothing harmful)
and be removed by `bluefire revert`, like the existing `win.*` backdoor checks.

## Windows scenarios: closer to a real CyberPatriot image

- [ ] **App update requirements.** A Windows `program.outdated` check (the counterpart of apt-only
      `package.outdated`): install an old version of an app the README says must be kept up to date (Chrome,
      Firefox, Thunderbird, Notepad++, 7-Zip, LibreOffice), scored when it is upgraded. Needs old installers in
      `msi_cache`. The README must name the app ("employees use X; keep it up to date").
- [ ] **Random installed apps.** A pool the seed picks from, so each image differs: a few legitimate business apps
      (some named in the README as required, so removing them is a penalty, some not mentioned at all), and
      prohibited ones. Today a scenario lists fixed programs.
- [ ] **Games.** Games installed as programs (from `msi_cache`) and as plain folders that are not in
      Settings > Apps (e.g. `C:\Program Files\<Game>`, `C:\Games\...`), scored when removed.
- [ ] **Fake malicious files and backdoors (inert):**
  - [ ] a "hacking tool" renamed to look like a Windows file in System32 (version info of netcat/mimikatz, does nothing),
        started by a service, task or Run key;
  - [ ] a backdoor **service** (`win.service` backdoor: unknown service pointing at an unsigned exe);
  - [ ] accessibility backdoor (sethc.exe / utilman.exe replaced, or an IFEO `Debugger` value);
  - [ ] a fake **listener**: an inert process listening on a port (like the netcat-on-a-port backdoor of past rounds);
  - [ ] hacking-tool files and archives left in user folders (SharpHound.zip, mimikatz, nc.exe, password crackers).
- [ ] Make the pools above `vars:`/`pools:` driven, so `windows11-*-hard` and `winserver2022-*-hard` get a different
      mix per seed.

## Engine

- [ ] Measure scoring-pass time on Windows Server 2022 with the per-pass query cache (Windows 11: ~3m45s -> ~30 s).
- [ ] Start gate: try the Edge kiosk window on Server 2022 (Edge first-run behaviour) and on a VM without network.

## Housekeeping

- [ ] Commit the four `*-hard` Windows scenarios with their `internal/docs/testdata` (`go test ./internal/docs -update`).
- [ ] `go test ./...` on Windows: docs testdata comparisons fail on CRLF line endings.
