# Live view of the Bluefire VMs on Proxmox: node load, every VM's CPU/RAM/IO, build progress + ETA, what the
# automated round is doing right now, the live score, and the latest results.  Ctrl+C to stop.
#   & .\lab\proxmox\watch.ps1            (PowerShell 7; a wide window, 140+ columns, looks best)
# The data comes from Get-BfLabSnapshot (snapshot.ps1, also what push.ps1 sends to the web dashboard); this file only draws it.
if ($PSVersionTable.PSVersion.Major -lt 7) { & pwsh.exe -NoProfile -File $PSCommandPath @args; exit }   # started from Windows PowerShell 5.1: run in 7
. (Join-Path $PSScriptRoot 'snapshot.ps1')   # pvel.ps1 (pve.ps1 + the Linux side) and Get-BfLabSnapshot
$ErrorActionPreference = 'Continue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

function Bar([double]$Pct, [int]$W = 20) { $n = [int][Math]::Round([Math]::Max(0, [Math]::Min(100, $Pct)) / 100 * $W); ('█' * $n) + ('░' * ($W - $n)) }
function Span([TimeSpan]$T) { if ($T.TotalHours -ge 1) { '{0}h{1:00}m' -f [int][Math]::Floor($T.TotalHours), $T.Minutes } else { '{0}m{1:00}s' -f $T.Minutes, $T.Seconds } }
function SpanS($Secs) { Span ([TimeSpan]::FromSeconds($Secs)) }

$Wait = 5   # seconds between refreshes, after the work of a refresh
function Get-Header([string]$State) { "  Bluefire on Proxmox  {0}  ·  updated in {1:N1}s  ·  {2}  ·  VM details refresh in the background  ·  Ctrl+C to stop" -f $now.ToString('HH:mm:ss'), $took, $State }
# Flicker-free output: every frame is one string of ANSI-coloured lines written over the old one from the top
# (no Clear-Host); each line clears its own rest, and whatever is left below the frame is cleared at the end.
$Ansi = @{ Gray = '37'; White = '97'; DarkGray = '90'; Cyan = '96'; DarkCyan = '36'; Green = '92'; DarkGreen = '32'
           Yellow = '93'; DarkYellow = '33'; Magenta = '95'; DarkMagenta = '35'; Red = '91'; DarkRed = '31' }
function Get-Width { try { [Math]::Max(40, [Console]::WindowWidth - 1) } catch { 200 } }
function Format-Line([string]$T, [string]$C) { $w = Get-Width; if ($T.Length -gt $w) { $T = $T.Substring(0, $w) }; "`e[$($Ansi[$C])m$T`e[0m`e[K" }
function Set-Header([string]$T) { [Console]::Write("`e[s`e[H" + (Format-Line $T 'Cyan') + "`e[u") }   # only the top line
function Add-VmDetail($v) {   # the build / round / score lines under one running practice VM
  $age = if ($null -ne $v.guest_age_s) { ' ({0:N0}s ago)' -f $v.guest_age_s } else { '' }; $lin = $v.linux
  if (-not $v.guest_ready) { Add "      … waiting for the guest agent (booting or rebooting)" 'DarkGray'; return }
  if ($b = $v.build) {
    Add ("      build  {0} {1,3}%  {2,-34} {3} elapsed   ~{4} left (done ~{5:HH:mm}){6}" -f (Bar $b.pct 30), $b.pct, $b.what, (SpanS $b.elapsed_s), (SpanS $b.left_s), [datetime]$b.eta, $age) $(if ($b.failed) { 'Red' } else { 'Cyan' })
    foreach ($l in @($b.tail)) { Add ('          ' + "$l".Substring(0, [Math]::Min(120, "$l".Length))) $(if ($l -match 'FAIL|error') { 'Red' } else { 'DarkGray' }) }
    return
  }
  $r = $v.round
  if ($v.phase -and -not $r.step) { Add ("      host   ▶ {0}  ({1} so far)" -f $v.phase, (SpanS $v.phase_s)) 'Magenta' }
  if ($r.step -eq 'forensics') { Add "      round  ▶ paste 1: downloading the scripts + $(if ($lin) { 'forensics report' } else { 'Forensics-Report' }) (as student)$age" 'Magenta' }
  elseif ($r.step -eq 'audit') { Add "      round  ▶ paste 1: run-all.sh --audit (as student)$age" 'Magenta' }
  elseif ($r.step -eq 'run') {
    if ($lin) { Add ("      round  ▶ paste 2: run-all.sh --apply   {0} changed  {1} reports/errors{2}" -f $r.cp_fixed, $r.cp_warn, $age) 'Magenta' }
    else { Add ("      round  ▶ paste 2: CP-Run.ps1 -ForensicsDone   {0} fixed  {1} warnings{2}" -f $r.cp_fixed, $r.cp_warn, $age) 'Magenta' }
    foreach ($l in @($r.cp_last)) { Add ('          ' + "$l".Substring(0, [Math]::Min(120, "$l".Length))) $(if ("$l" -match '^\[!\]|\[REPORT|\[ERROR\]') { 'DarkYellow' } else { 'DarkGray' }) }
  }
  if ($sc = $v.score) {
    $clock = if ($sc.waiting) { 'round NOT STARTED' } else { 'round {0}{1}' -f (SpanS $sc.round_s), $(if ($sc.limit_min) { " / $($sc.limit_min)m" } else { '' }) }
    Add ("      score  {0} {1,3:N0}%  {2}/{3} pts  issues {4}/{5}  penalties {6}  pass #{7}  {8}" -f (Bar $sc.pct 30), $sc.pct, $sc.total, $sc.max, $sc.found, $sc.scored, $sc.penalties, $sc.seq, $clock) $(if ($sc.pct -ge 100) { 'Green' } elseif ($sc.penalties) { 'Yellow' } else { 'White' })
  }
  else { Add "      score  (engine not answering yet: first scoring pass running)" 'DarkGray' }
}
$took = 0
[Console]::Write("`e[2J")   # clear once at start
try {
while ($true) {
  $now = Get-Date; $lines = [Collections.Generic.List[object]]::new()
  function Add([string]$T, [string]$C = 'Gray') { $lines.Add([pscustomobject]@{ T = $T; C = $C }) }
  $s = Get-BfLabSnapshot

  if ($s.error) { Add "  Proxmox not answering: $($s.error.Substring(0, [Math]::Min(100, $s.error.Length)))   (Tailscale down?)" 'Red' }
  else {
    $n = $s.node
    Add ("  node {0,-10} cpu {1} {2,3:N0}%   ram {3} {4,3:N0}% ({5:N0}/{6:N0} GB)   {7} {8:N0}/{9:N0} GB used" -f $n.name, (Bar $n.cpu_pct 12), $n.cpu_pct, (Bar $n.mem_pct 12), $n.mem_pct, $n.mem_used_gb, $n.mem_total_gb, $n.storage, $n.storage_used_gb, $n.storage_total_gb) 'Cyan'
    foreach ($c in $s.pools) {
      Add ("  pool {0,-10} cores {1} {2,2}/{3}   ram {4} {5,3:N0}/{6} GB   declared disk {7} {8:N0}/{9} GB   running {10}/{11}" -f $c.name, (Bar (100 * $c.cores / $c.core_limit) 12), $c.cores, $c.core_limit, (Bar (100 * $c.ram_gb / $c.ram_limit_gb) 12), $c.ram_gb, $c.ram_limit_gb, (Bar (100 * $c.decl_disk_gb / $c.disk_limit_gb) 12), $c.decl_disk_gb, $c.disk_limit_gb, $c.running, $c.run_limit) $(if ($c.near_limit) { 'Yellow' } else { 'Cyan' })
    }
    Add ''

    $names = @{ 1 = 'Rounds in play'; 2 = 'Building'; 3 = 'Running: built, played, or not checked yet'; 4 = 'Off' }
    foreach ($gk in 1..4) {
      $bs = @($s.vms | Where-Object group -eq $gk); if (-not $bs) { continue }   # already sorted by name
      Add ("  {0} ({1}) {2}" -f $names[$gk], $bs.Count, ('─' * [Math]::Max(4, 60 - $names[$gk].Length))) 'Cyan'
      foreach ($v in $bs) {
        $st = $v.state
        $color = switch ($gk) { 1 { 'Magenta' } 2 { if ($st -eq 'building') { 'Yellow' } else { 'Red' } } 3 { 'Green' } default { 'DarkGray' } }
        if ($v.status -ne 'running') { Add ("  ○ {0,-20} VM {1,-4} {2,-30} {3}  ·  {4}" -f $v.name, $v.id, $v.scenario, $(if ($st) { $st } else { 'off' }), $v.who) $color }
        else {
          Add ("  ● {0,-20} VM {1,-4} {2,-30} {3}  ·  {4}" -f $v.name, $v.id, $v.scenario, $(if ($st) { $st } else { 'running' }), $v.who) $color
          Add ("      cpu {0} {1,3:N0}%   ram {2,4:N1} GB   disk {3,5:N1} MB/s   net {4,5:N1} MB/s   up {5}" -f (Bar $v.cpu_pct 12), $v.cpu_pct, $v.mem_gb, $v.disk_mbs, $v.net_mbs, (SpanS $v.uptime_s)) 'DarkGray'
          if ($v.practice) { Add-VmDetail $v }
        }
        if ($gk -eq 4) { continue }
        Add ''
      }
      if ($gk -eq 4) { Add '' }
    }
    if (-not $s.vms.Count) { Add '  no practice VMs in the pool' 'DarkGray'; Add '' }
    if ($s.templates) { Add ("  templates  " + (($s.templates | ForEach-Object { "$($_.id) $($_.name)$(if ($_.running) { ' (RUNNING)' })" }) -join '   ·   ')) 'DarkGreen' }
  }

  Add ''
  Add '  latest results' 'Cyan'
  if (-not $s.results) { Add '    (none yet)' 'DarkGray' }
  foreach ($x in $s.results) {
    Add ("    {0:MM-dd HH:mm}  {1,-18} {2} {3,5:N1}%  {4,3}/{5,-3}  round {6,-7} run {7,-7} misses {8}{9}" -f [datetime]$x.ts, $x.name, (Bar $x.pct 15), $x.pct, $x.score, $x.max, (SpanS $x.roundSec), $(if ($x.runSec) { SpanS $x.runSec } else { '-' }), $(if ($null -ne $x.missCount) { $x.missCount } else { @($x.misses).Count }), $(if ($x.host -eq 'other') { '   other host' } else { '' })) $(if ($x.pct -ge 100) { 'Green' } else { 'Yellow' })
  }

  $took = ((Get-Date) - $now).TotalSeconds
  $h = try { [Console]::WindowHeight - 1 } catch { 200 }
  $frame = @((Format-Line (Get-Header "next refresh in $Wait s  $('●' * $Wait)") 'Cyan'), (Format-Line '' 'Gray')) + @($lines | ForEach-Object { Format-Line $_.T $_.C })
  if ($frame.Count -gt $h) { $frame = @($frame[0..($h - 2)]) + @(Format-Line ("  … {0} more lines: make the window taller" -f ($frame.Count - $h + 1)) 'DarkGray') }
  [Console]::Write("`e[?25l`e[H" + ($frame -join "`n") + "`e[J")
  # Live countdown on the top line (rewritten in place), then "refreshing" while the next round of API calls runs.
  for ($i = $Wait; $i -ge 1; $i--) { Set-Header (Get-Header ("next refresh in {0}s  {1}{2}" -f $i, ('●' * $i), ('○' * ($Wait - $i)))); Start-Sleep 1 }
  Set-Header (Get-Header '⟳ refreshing…')
}
} finally { [Console]::Write("`e[0m`e[?25h`n") }   # Ctrl+C: colours off, cursor back
