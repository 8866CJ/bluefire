# End-to-end test on a real, DISPOSABLE Windows machine:
# build an image, check the scoring service, score clean (0), run the
# reference fix script (full marks), break a required item (penalty).
#   powershell -File test\windows\e2e.ps1 <dir-with-exes> <scenario.yaml> <fix.ps1>
param([string]$Bin, [string]$Scenario, [string]$Fix)
$ErrorActionPreference = 'Stop'
if (-not (Test-Path C:\bluefire-practice-vm)) { throw "C:\bluefire-practice-vm is missing: this test only runs on a disposable machine" }
$work = 'C:\bf-build'; New-Item -ItemType Directory $work -Force | Out-Null
Copy-Item "$Bin\bluefire.exe", "$Bin\bluefire-engine.exe" $work
Copy-Item "$Bin\bluefire.exe" C:\bf-keep.exe          # the build deletes its own inputs
Copy-Item $Scenario "$work\scenario.yaml"
Set-Content "$work\pass.txt" 'coach'
$max = [int]((& "$Bin\bluefire.exe" validate $Scenario) -replace '.*maximum score (\d+).*', '$1')

Write-Host "=== build"
& "$work\bluefire.exe" build "$work\scenario.yaml" --apply --start --debug-pass-file "$work\pass.txt" 2>&1 | Select-Object -Last 12
if ($LASTEXITCODE -ne 0) { throw "build failed" }
if (Test-Path "$work\scenario.yaml") { throw "the scenario file was left on the image" }

Write-Host "=== scoring service"
Start-Sleep 6
$svc = Get-Service BluefireEngine
if ($svc.Status -ne 'Running' -or $svc.StartType -ne 'Automatic') {
  Write-Host "--- diagnostics"
  sc.exe qc BluefireEngine; sc.exe query BluefireEngine
  Get-Content C:\ProgramData\Bluefire\engine-error.log -ErrorAction SilentlyContinue
  Get-WinEvent -FilterHashtable @{LogName='System'; ProviderName='Service Control Manager'} -MaxEvents 6 -ErrorAction SilentlyContinue | ForEach-Object { $_.Message.Substring(0, [Math]::Min(300, $_.Message.Length)) }
  & C:\Bluefire\bluefire-engine.exe once
  throw "service state: $($svc.Status) / $($svc.StartType)"
}
$page = (Invoke-WebRequest http://127.0.0.1:8640/ -UseBasicParsing).Content
if ($page -notmatch 'Score Report') { throw "the engine's local page is not serving the report" }
if (-not (Test-Path C:\Bluefire\ScoreReport.html)) { throw "no ScoreReport.html" }
Write-Host "ok: BluefireEngine service is running, set to Automatic, and serves the report"
foreach ($f in 'README.html', 'Bluefire Score Report.url', 'Forensics Question 1.txt') {
  if (-not (Get-ChildItem "C:\Users\*\Desktop\$f" -ErrorAction SilentlyContinue)) { throw "missing on the desktop: $f" }
}
Write-Host "ok: README, score report shortcut and forensics question are on the desktop"

function Score { [int]((& C:\Bluefire\bluefire-engine.exe once) -replace ' points.*', '') }
function Expect($what, $want) {
  $got = Score
  if ($got -ne $want) {
    Write-Host "FAIL: ${what}: score $got, want $want"
    ((& C:\Bluefire\bluefire-engine.exe debug coach) -replace '<[^>]*>', ' ') -split "`n" | Select-String ' fail ' | Select-Object -First 30 | ForEach-Object { $_.Line.Substring(0, [Math]::Min(300, $_.Line.Length)) }
    exit 1
  }
  Write-Host "ok: $what = $got"
}
Expect 'clean image' 0
# the engine program itself lists every check type it supports (the same on all images); scan the data files
$leak = Get-ChildItem C:\Bluefire, C:\ProgramData\Bluefire -Recurse -File -Exclude *.exe | Select-String -SimpleMatch 'user.unauthorized', 'win.secpol' -List
if ($leak) { throw "plaintext check definitions on the image: $($leak.Path)" }
Write-Host "ok: no plaintext check definitions on the image"

& powershell -NoProfile -ExecutionPolicy Bypass -File $Fix | Out-Null
Expect 'after fix script' $max

net localgroup Administrators orla /delete | Out-Null
$got = Score
if ($got -ge $max) { throw "demoting an authorized administrator cost nothing" }
Write-Host "ok: demoting an authorized administrator -> $got (penalty applied)"

Write-Host "=== service restart keeps the score"
Restart-Service BluefireEngine; Start-Sleep 5
Expect 'after restarting the service' $got
