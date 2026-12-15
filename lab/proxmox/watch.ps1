# Live view of the Bluefire VMs on Proxmox: node load, every VM's CPU/RAM/IO, build progress + ETA, what the
# automated round is doing right now, the live score, and the latest results.  Ctrl+C to stop.
#   & .\lab\proxmox\watch.ps1            (PowerShell 7; a wide window, 140+ columns, looks best)
if ($PSVersionTable.PSVersion.Major -lt 7) { & pwsh.exe -NoProfile -File $PSCommandPath @args; exit }   # started from Windows PowerShell 5.1: run in 7
. (Join-Path $PSScriptRoot 'pvel.ps1')   # pve.ps1 + the Linux side (pool colby-linux): one dashboard for either pool
$ErrorActionPreference = 'Continue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

function Bar([double]$Pct, [int]$W = 20) { $n = [int][Math]::Round([Math]::Max(0, [Math]::Min(100, $Pct)) / 100 * $W); ('█' * $n) + ('░' * ($W - $n)) }
function Rate($Now, $Prev, $Secs) { if ($null -eq $Prev -or $Secs -le 0) { 0 } else { [Math]::Max(0, ($Now - $Prev) / 1MB / $Secs) } }
function Span([TimeSpan]$T) { if ($T.TotalHours -ge 1) { '{0}h{1:00}m' -f [int][Math]::Floor($T.TotalHours), $T.Minutes } else { '{0}m{1:00}s' -f $T.Minutes, $T.Seconds } }
$checks = @{}
function Get-TotalChecks([string]$Scenario) {
  if (-not $checks.ContainsKey($Scenario)) {
    $o = & $BfExe validate (Join-Path $RepoDir "scenarios/$Scenario.yaml") 2>&1 | Out-String
    $checks[$Scenario] = if ($o -match '(\d+) checks') { [int]$matches[1] } else { 0 }
  }
  $checks[$Scenario]
}

# One guest-agent call per VM visit: build log tail, round-loop step, hardening log tail, live score.
$GuestProbe = @'
$ErrorActionPreference = 'SilentlyContinue'
$b = 'C:\Windows\Temp\bf-build.log'; $L = 'C:\Windows\Temp\bf-loop'
$build = if (Test-Path $b) { @(Get-Content $b | Where-Object { $_ -and $_ -notmatch '^\*+$|Version|PSEdition|PSCompatible|Serialization|WSManStack|PSRemoting|CLRVersion|^Start time|^Username|^RunAs|^Configuration|^Machine|^Host Application|^Process ID|transcript|^End time' }) } else { @() }
$step = if ((Test-Path "$L\run.out") -and -not (Test-Path "$L\run.done")) { 'run' } elseif ((Test-Path "$L\forensics.out") -and -not (Test-Path "$L\forensics.done")) { 'forensics' } else { '' }
$w = Get-ChildItem C:\Users\*\Desktop\cp-linux-hardening-*\windows -Directory | Select-Object -First 1
$log = if ($w) { Get-ChildItem $w.FullName -Filter 'cp-log-*.txt' | Sort-Object LastWriteTime | Select-Object -Last 1 }
$cp = if ($log) { @(Get-Content $log.FullName | Where-Object { $_ -match '^\[[+!*t]\]' } | ForEach-Object { [string]$_ }) } else { @() }
$rep = try { (Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8640/api/report -TimeoutSec 4).Content | ConvertFrom-Json } catch { $null }
@{ launch = [bool](Get-ScheduledTask -TaskName bf-launch -ErrorAction SilentlyContinue); bluefire = (Test-Path C:\Bluefire)
   checks = @($build | Where-Object { $_ -match '^== \S+ \([^)]+\)$' -and $_ -notmatch '^== (accounts|README|scoring engine|cleanup)' }).Count
   stage = @($build | Where-Object { $_ -match '^== (accounts|README|scoring engine|cleanup)' } | Select-Object -Last 1) -join ''
   failed = @($build | Where-Object { $_ -match 'BF-FAILED' } | Select-Object -Last 1) -join ''
   tail = @($build | Select-Object -Last 3 | ForEach-Object { [string]$_ }); step = $step
   cpFixed = @($cp -match '^\[\+\]').Count; cpWarn = @($cp -match '^\[!\]').Count
   cpLast = @($cp -notmatch '^\[t\]' | Select-Object -Last 2)
   score = if ($rep) { @{ p = $rep.points; pen = $rep.penalties; max = $rep.max; found = $rep.found; scored = $rep.scored; el = $rep.elapsed; lim = $rep.time_limit; wait = [bool]$rep.waiting; seq = $rep.seq } } } | ConvertTo-Json -Compress -Depth 4
'@

# The same fields from a Linux guest (bash + python3, both on every Ubuntu/Mint/Debian desktop): build log, round step
# (/var/tmp/bf-loop), cp-linux-hardening's log, live score.
$GuestProbeL = @'
python3 - <<'PY'
import glob, json, os, re, urllib.request
def lines(p):
    try: return [l.rstrip('\n') for l in open(p, errors='replace')]
    except OSError: return []
build = [l for l in lines('/var/log/bf-build.log') if l.strip()]
L = '/var/tmp/bf-loop'
step = next((t for t in ('run', 'audit', 'forensics') if os.path.exists(f'{L}/{t}.out') and not os.path.exists(f'{L}/{t}.done')), '')
logs = sorted(glob.glob('/root/cp-log-*.txt'), key=os.path.getmtime)
cp = [l for l in lines(logs[-1])] if logs else []
st = [l for l in cp if re.match(r'^\d\d:\d\d:\d\d \[', l)]
try: rep = json.load(urllib.request.urlopen('http://127.0.0.1:8640/api/report', timeout=4))
except Exception: rep = None
print(json.dumps({
  'launch': os.path.exists('/etc/systemd/system/bf-launch.service'), 'bluefire': os.path.isdir('/opt/bluefire'),
  'checks': len([l for l in build if re.match(r'^== \S+ \([^)]+\)$', l) and not re.match(r'^== (accounts|README|scoring engine|cleanup)', l)]),
  'stage': next((l for l in reversed(build) if re.match(r'^== (accounts|README|scoring engine|cleanup)', l)), ''),
  'failed': next((l for l in reversed(build) if 'BF-FAILED' in l), ''), 'tail': build[-3:], 'step': step,
  'cpFixed': sum('[CHANGED]' in l for l in st), 'cpWarn': sum(('[REPORT' in l or '[ERROR]' in l) for l in st), 'cpLast': st[-2:],
  'score': {'p': rep['points'], 'pen': rep['penalties'], 'max': rep['max'], 'found': rep['found'], 'scored': rep['scored'], 'el': rep['elapsed'],
            'lim': rep.get('time_limit'), 'wait': bool(rep.get('waiting')), 'seq': rep.get('seq')} if rep else None}))
PY
'@

$Wait = 5   # seconds between refreshes, after the work of a refresh
function Get-Header([string]$State) { "  Bluefire on Proxmox  {0}  ·  updated in {1:N1}s  ·  {2}  ·  VM details refresh in the background  ·  Ctrl+C to stop" -f $now.ToString('HH:mm:ss'), $took, $State }
# Flicker-free output: every frame is one string of ANSI-coloured lines written over the old one from the top
# (no Clear-Host); each line clears its own rest, and whatever is left below the frame is cleared at the end.
$Ansi = @{ Gray = '37'; White = '97'; DarkGray = '90'; Cyan = '96'; DarkCyan = '36'; Green = '92'; DarkGreen = '32'
           Yellow = '93'; DarkYellow = '33'; Magenta = '95'; DarkMagenta = '35'; Red = '91'; DarkRed = '31' }
function Get-Width { try { [Math]::Max(40, [Console]::WindowWidth - 1) } catch { 200 } }
function Format-Line([string]$T, [string]$C) { $w = Get-Width; if ($T.Length -gt $w) { $T = $T.Substring(0, $w) }; "`e[$($Ansi[$C])m$T`e[0m`e[K" }
function Set-Header([string]$T) { [Console]::Write("`e[s`e[H" + (Format-Line $T 'Cyan') + "`e[u") }   # only the top line
$took = 0; $prev = @{}; $seen = @{}; $guest = @{}; $guestAt = @{}; $jobs = @{}; $tick = 0
$PveScript = Join-Path $PSScriptRoot 'pvel.ps1'
function Test-LinuxVm($R, $V) { [bool]$V.linux -or $R.name -match '^(bfl-|tplL-)' }
[Console]::Write("`e[2J")   # clear once at start
try {
while ($true) {
  $now = Get-Date; $lines = [Collections.Generic.List[object]]::new()
  function Add([string]$T, [string]$C = 'Gray') { $lines.Add([pscustomobject]@{ T = $T; C = $C }) }
  try {
    $c = Get-PveCfg
    $node = Invoke-Pve GET "$(Get-PveNodePath)/status"
    $sto = Invoke-Pve GET "$(Get-PveNodePath)/storage/$($c.storage)/status"
    $DiskLimitGB = if ($c.diskLimitGB) { $c.diskLimitGB } else { 500 }   # pool caps (Ian's colby-limits hookscript): set them in pve.json
    $RunLimit = if ($c.runningLimit) { $c.runningLimit } else { 3 }   # 3 running VMs, 6 cores / 16 GB each
    $CoreLimit = if ($c.coreLimit) { $c.coreLimit } else { 18 }; $RamLimitGB = if ($c.ramLimitGB) { $c.ramLimitGB } else { 48 }
    $res = @(Invoke-Pve GET '/cluster/resources?type=vm' | Where-Object { $_.pool -eq $c.pool } | Sort-Object vmid)
    $err = $null
  } catch { $err = "$_" }
  $vms = @{}; foreach ($v in Get-PveVms) { $vms[[int]$v.VmId] = Get-PveVm $v.Name }

  if ($err) { Add "  Proxmox not answering: $($err.Substring(0, [Math]::Min(100, $err.Length)))   (Tailscale down?)" 'Red' }
  else {
    $cpu = $node.cpu * 100; $mem = 100 * $node.memory.used / $node.memory.total
    $decl = ($res | Measure-Object maxdisk -Sum).Sum / 1GB
    $on = @($res | Where-Object status -eq 'running'); $cores = [int]($on | Measure-Object maxcpu -Sum).Sum; $ramGB = [double]($on | Measure-Object maxmem -Sum).Sum / 1GB
    Add ("  node {0,-10} cpu {1} {2,3:N0}%   ram {3} {4,3:N0}% ({5:N0}/{6:N0} GB)   {7} {8:N0}/{9:N0} GB used" -f $c.node, (Bar $cpu 12), $cpu, (Bar $mem 12), $mem, ($node.memory.used / 1GB), ($node.memory.total / 1GB), $c.storage, ($sto.used / 1GB), ($sto.total / 1GB)) 'Cyan'
    Add ("  pool {0,-10} cores {1} {2,2}/{3}   ram {4} {5,3:N0}/{6} GB   declared disk {7} {8:N0}/{9} GB   running {10}/{11}" -f $c.pool, (Bar (100 * $cores / $CoreLimit) 12), $cores, $CoreLimit, (Bar (100 * $ramGB / $RamLimitGB) 12), $ramGB, $RamLimitGB, (Bar (100 * $decl / $DiskLimitGB) 12), $decl, $DiskLimitGB, $on.Count, $RunLimit) $(if ($on.Count -ge $RunLimit -or $cores -gt $CoreLimit * 0.85 -or $ramGB -gt $RamLimitGB * 0.85 -or $decl -gt $DiskLimitGB * 0.9) { 'Yellow' } else { 'Cyan' })
    Add ''

    # Guest data: one background thread per running VM (a guest-agent call takes 4+ s); the screen never waits for it.
    $running = @($res | Where-Object { $_.status -eq 'running' -and -not $_.template })
    foreach ($r in $running) {
      $id = [int]$r.vmid; $j = $jobs[$id]
      if ($j -and $j.State -ne 'Running') {
        $o = Receive-Job $j -ErrorAction SilentlyContinue; Remove-Job $j -Force; $jobs.Remove($id)
        if ($o) { try { $guest[$id] = "$o" | ConvertFrom-Json; $guestAt[$id] = $now } catch { } }
      }
      if (-not $jobs.ContainsKey($id)) {
        $jobs[$id] = if (Test-LinuxVm $r $vms[$id]) { Start-ThreadJob { . $using:PveScript; Invoke-PveGuestSh $using:id $using:GuestProbeL 25 } }
                     else { Start-ThreadJob { . $using:PveScript; Invoke-PveGuest $using:id $using:GuestProbe 25 } }
      }
    }

    $blocks = [Collections.Generic.List[object]]::new(); $tpls = @(); $outer = $lines
    $live = @{}
    foreach ($r in $res) {
      $lines = $outer
      $id = [int]$r.vmid; $p = $prev[$id]; $secs = if ($p) { ($now - $p.At).TotalSeconds } else { 0 }
      $dr = Rate ($r.diskread + $r.diskwrite) $p.Disk $secs; $nr = Rate ($r.netin + $r.netout) $p.Net $secs
      $prev[$id] = @{ At = $now; Disk = $r.diskread + $r.diskwrite; Net = $r.netin + $r.netout }
      $v = $vms[$id]
      if (-not $v -and -not $r.template -and $r.name -match '^bfl?-(.+)-s(\d+)$') {   # made by another machine's pipeline: no state file here
        $key = $matches[1]
        $sc = if ($r.name -like 'bfl-*') { Get-ChildItem (Join-Path $RepoDir 'scenarios') -Filter "$key-*.yaml" -ErrorAction SilentlyContinue | Select-Object -First 1 }   # Linux: the OS is in the name
              else { Get-ChildItem (Join-Path $RepoDir 'scenarios') -Filter "win*-$key-*.yaml" -ErrorAction SilentlyContinue | Sort-Object { $_.Name -notmatch '-hard' } | Select-Object -First 1 }
        $g0 = $guest[$id]
        $st = if (-not $g0) { 'checking…' } elseif ($g0.launch -and -not $g0.bluefire) { 'building' } elseif ($g0.step -or ($g0.score -and -not $g0.score.wait)) { 'playing' } else { 'built' }   # round clock running = playing
        $v = @{ name = $r.name; scenario = $(if ($sc) { $sc.BaseName } else { '' }); status = $st; created = $now.AddSeconds(-$r.uptime).ToString('o'); other = $true }
        if ($st -eq 'playing' -and $r.status -eq 'running' -and $g0.score.max -and $g0.score.el) {   # remember the other host's round; logged when it ends
          $live[$r.name] = 1; $sg = $g0.score
          $seen[$r.name] = [ordered]@{ ts = $now.ToString('o'); name = $r.name; scenario = $v.scenario; score = $sg.p + $sg.pen; points = $sg.p; penalties = $sg.pen; max = $sg.max; found = $sg.found; scored = $sg.scored
            pct = [math]::Round(100 * ($sg.p + $sg.pen) / $sg.max, 1); roundSec = $sg.el; runSec = 0; missCount = $sg.scored - $sg.found; misses = @(); host = 'other'; note = 'last score seen by watch.ps1' }
        }
      }
      if ($r.template) { $tpls += "$id $($r.name)$(if ($r.status -eq 'running') { ' (RUNNING)' })"; continue }
      $st = if ($v) { $v.status } else { '' }
      $grp = if ($r.status -ne 'running') { 4 } elseif ($st -eq 'playing') { 1 } elseif ($st -in 'building', 'failed', 'timeout') { 2 } else { 3 }
      $lines = [Collections.Generic.List[object]]::new(); $blocks.Add([pscustomobject]@{ G = $grp; K = $r.name; L = $lines })
      $who = if ($v.other) { 'other host' } elseif ($v) { 'this PC' } else { 'not a practice VM' }
      $color = switch ($grp) { 1 { 'Magenta' } 2 { if ($st -eq 'building') { 'Yellow' } else { 'Red' } } 3 { 'Green' } default { 'DarkGray' } }
      if ($r.status -ne 'running') { Add ("  ○ {0,-20} VM {1,-4} {2,-30} {3}  ·  {4}" -f $r.name, $id, $v.scenario, $(if ($st) { $st } else { 'off' }), $who) $color; continue }
      Add ("  ● {0,-20} VM {1,-4} {2,-30} {3}  ·  {4}" -f $r.name, $id, $v.scenario, $(if ($st) { $st } else { 'running' }), $who) $color
      $vc = $r.cpu * 100
      Add ("      cpu {0} {1,3:N0}%   ram {2,4:N1} GB   disk {3,5:N1} MB/s   net {4,5:N1} MB/s   up {5}" -f (Bar $vc 12), $vc, ($r.mem / 1GB), $dr, $nr, (Span ([TimeSpan]::FromSeconds($r.uptime)))) 'DarkGray'
      if (-not $v) { continue }
      $g = $guest[$id]; $lin = Test-LinuxVm $r $v
      $age = if ($guestAt[$id]) { ' ({0:N0}s ago)' -f ($now - $guestAt[$id]).TotalSeconds } else { '' }
      if (-not $g) { Add "      … waiting for the guest agent (booting or rebooting)" 'DarkGray'; continue }

      if ($v.status -eq 'building') {
        $total = Get-TotalChecks $v.scenario; $el = $now - [datetime]$v.created
        $pct, $what = if ($g.failed) { 100, 'FAILED' }
          elseif ($g.stage -match 'cleanup') { 97, 'cleanup' } elseif ($g.stage -match 'scoring engine') { 94, 'installing the scoring engine' }
          elseif ($g.stage -match 'README') { 92, 'writing the README' }
          elseif ($g.checks) { (35 + [int](55 * $g.checks / [Math]::Max($total, $g.checks))), ('check {0}/{1}' -f $g.checks, $total) }
          elseif ($g.stage -match 'accounts') { 33, 'creating accounts' }
          elseif (@($g.tail).Count) { [int][Math]::Min(30, 2 * $el.TotalMinutes), $(if ($lin) { 'rename / starting the build' } else { 'rename / IIS / starting the build' }) }
          else { [int][Math]::Min(25, 2 * $el.TotalMinutes), 'booting, waiting for bf-launch' }
        $left = if ($pct -ge 35 -and $pct -lt 100) { [TimeSpan]::FromMinutes($el.TotalMinutes / $pct * (100 - $pct)) } else { [TimeSpan]::FromMinutes([Math]::Max(1, 25 - $el.TotalMinutes)) }
        Add ("      build  {0} {1,3}%  {2,-34} {3} elapsed   ~{4} left (done ~{5:HH:mm}){6}" -f (Bar $pct 30), $pct, $what, (Span $el), (Span $left), ($now + $left), $age) $(if ($g.failed) { 'Red' } else { 'Cyan' })
        foreach ($l in @($g.tail)) { Add ('          ' + "$l".Substring(0, [Math]::Min(120, "$l".Length))) $(if ($l -match 'FAIL|error') { 'Red' } else { 'DarkGray' }) }
        continue
      }
      if ($v.phase -and -not $g.step) { Add ("      host   ▶ {0}  ({1} so far)" -f $v.phase, (Span ($now - [datetime]$v.phaseAt))) 'Magenta' }
      if ($g.step -eq 'forensics') { Add "      round  ▶ paste 1: downloading the scripts + $(if ($lin) { 'forensics report' } else { 'Forensics-Report' }) (as student)$age" 'Magenta' }
      elseif ($g.step -eq 'audit') { Add "      round  ▶ paste 1: run-all.sh --audit (as student)$age" 'Magenta' }
      elseif ($g.step -eq 'run') {
        if ($lin) { Add ("      round  ▶ paste 2: run-all.sh --apply   {0} changed  {1} reports/errors{2}" -f $g.cpFixed, $g.cpWarn, $age) 'Magenta' }
        else { Add ("      round  ▶ paste 2: CP-Run.ps1 -ForensicsDone   {0} fixed  {1} warnings{2}" -f $g.cpFixed, $g.cpWarn, $age) 'Magenta' }
        foreach ($l in @($g.cpLast)) { Add ('          ' + "$l".Substring(0, [Math]::Min(120, "$l".Length))) $(if ("$l" -match '^\[!\]|\[REPORT|\[ERROR\]') { 'DarkYellow' } else { 'DarkGray' }) }
      }
      if ($g.score) {
        $s = $g.score; $sc = $s.p + $s.pen; $pct = if ($s.max) { 100 * $sc / $s.max } else { 0 }
        $clock = if ($s.wait) { 'round NOT STARTED' } else { 'round {0}{1}' -f (Span ([TimeSpan]::FromSeconds($s.el))), $(if ($s.lim) { " / $($s.lim)m" } else { '' }) }
        Add ("      score  {0} {1,3:N0}%  {2}/{3} pts  issues {4}/{5}  penalties {6}  pass #{7}  {8}" -f (Bar $pct 30), $pct, $sc, $s.max, $s.found, $s.scored, $s.pen, $s.seq, $clock) $(if ($pct -ge 100) { 'Green' } elseif ($s.pen) { 'Yellow' } else { 'White' })
      }
      else { Add "      score  (engine not answering yet: first scoring pass running)" 'DarkGray' }
    }
    $lines = $outer
    $names = @{ 1 = 'Rounds in play'; 2 = 'Building'; 3 = 'Running: built, played, or not checked yet'; 4 = 'Off' }
    foreach ($gk in 1..4) {
      $bs = @($blocks | Where-Object G -eq $gk | Sort-Object K); if (-not $bs) { continue }
      Add ("  {0} ({1}) {2}" -f $names[$gk], $bs.Count, ('─' * [Math]::Max(4, 60 - $names[$gk].Length))) 'Cyan'
      foreach ($b in $bs) { foreach ($o in $b.L) { $lines.Add($o) }; if ($gk -lt 4) { Add '' } }
      if ($gk -eq 4) { Add '' }
    }
    # ponytail: only rounds that end while this dashboard is open get logged; the other host's own results.ndjson is the full record
    foreach ($k in @($seen.Keys | Where-Object { -not $live[$_] })) { $seen[$k] | ConvertTo-Json -Compress -Depth 3 | Add-Content $Results; $seen.Remove($k) }
    if (-not $blocks.Count) { Add '  no practice VMs in the pool' 'DarkGray'; Add '' }
    if ($tpls) { Add ("  templates  " + ($tpls -join '   ·   ')) 'DarkGreen' }
  }

  Add ''
  Add '  latest results' 'Cyan'
  $rows = @(Get-Content $Results -ErrorAction SilentlyContinue | Select-Object -Last 6 | ForEach-Object { $_ | ConvertFrom-Json })
  if (-not $rows) { Add '    (none yet)' 'DarkGray' }
  foreach ($x in $rows) {
    Add ("    {0:MM-dd HH:mm}  {1,-18} {2} {3,5:N1}%  {4,3}/{5,-3}  round {6,-7} run {7,-7} misses {8}{9}" -f [datetime]$x.ts, $x.name, (Bar $x.pct 15), $x.pct, $x.score, $x.max, (Span ([TimeSpan]::FromSeconds($x.roundSec))), $(if ($x.runSec) { Span ([TimeSpan]::FromSeconds($x.runSec)) } else { '-' }), $(if ($null -ne $x.missCount) { $x.missCount } else { @($x.misses).Count }), $(if ($x.host -eq 'other') { '   other host' } else { '' })) $(if ($x.pct -ge 100) { 'Green' } else { 'Yellow' })
  }

  $took = ((Get-Date) - $now).TotalSeconds
  $h = try { [Console]::WindowHeight - 1 } catch { 200 }
  $frame = @((Format-Line (Get-Header "next refresh in $Wait s  $('●' * $Wait)") 'Cyan'), (Format-Line '' 'Gray')) + @($lines | ForEach-Object { Format-Line $_.T $_.C })
  if ($frame.Count -gt $h) { $frame = @($frame[0..($h - 2)]) + @(Format-Line ("  … {0} more lines: make the window taller" -f ($frame.Count - $h + 1)) 'DarkGray') }
  [Console]::Write("`e[?25l`e[H" + ($frame -join "`n") + "`e[J")
  $tick++
  # Live countdown on the top line (rewritten in place), then "refreshing" while the next round of API calls runs.
  for ($i = $Wait; $i -ge 1; $i--) { Set-Header (Get-Header ("next refresh in {0}s  {1}{2}" -f $i, ('●' * $i), ('○' * ($Wait - $i)))); Start-Sleep 1 }
  Set-Header (Get-Header '⟳ refreshing…')
}
} finally { [Console]::Write("`e[0m`e[?25h`n") }   # Ctrl+C: colours off, cursor back
