# Tools CD entry point. Started at boot by the template's bf-launch task (as the
# student account, elevated, no window). Reads the scenario CD (label BFSCEN),
# builds, removes every trace and shuts down. On any failure it leaves the VM
# running and the reason in C:\Windows\Temp\bf-build.log.
$ErrorActionPreference = 'Continue'
$log = 'C:\Windows\Temp\bf-build.log'
Start-Transcript $log -Force | Out-Null
function Stop-Failed([string]$Why) { "BF-FAILED: $Why"; Stop-Transcript | Out-Null; exit 1 }

$tools = Split-Path -Parent $PSCommandPath
$scen = (Get-Volume | Where-Object FileSystemLabel -eq 'BFSCEN' | Select-Object -First 1).DriveLetter
if (-not $scen) { Stop-Failed 'no scenario CD (label BFSCEN) attached' }
$meta = Get-Content "${scen}:\meta.json" -Raw | ConvertFrom-Json

# Stage 1: give the clone its own computer name, then reboot (this task runs again).
if ($env:COMPUTERNAME -ne $meta.hostname) {
  "renaming $env:COMPUTERNAME -> $($meta.hostname)"
  Rename-Computer -NewName $meta.hostname -Force
  Stop-Transcript | Out-Null
  Restart-Computer -Force
  exit 0
}

# Stage 2 (scenarios with domain:): promote to the first domain controller of a new forest, then reboot (this task runs again).
if ($meta.domain -and (Get-CimInstance Win32_ComputerSystem).DomainRole -lt 4) {
  "promoting $env:COMPUTERNAME to the domain controller of $($meta.domain)"
  Install-WindowsFeature AD-Domain-Services, DNS -IncludeManagementTools | Out-String
  # The built-in Administrator becomes the domain's; promotion refuses a blank or weak password on it.
  $dsrm = 'Bf#' + $meta.pass + 'aA1!'
  net.exe user Administrator $dsrm | Out-Null
  $nb = (($meta.domain -split '\.')[0] -replace '[^A-Za-z0-9]', '').ToUpper(); $nb = $nb.Substring(0, [Math]::Min(15, $nb.Length))
  Import-Module ADDSDeployment
  $r = Install-ADDSForest -DomainName $meta.domain -DomainNetbiosName $nb -InstallDns -SafeModeAdministratorPassword (ConvertTo-SecureString $dsrm -AsPlainText -Force) -NoRebootOnCompletion -Force -WarningAction SilentlyContinue
  $r | Out-String
  if ("$($r.Status)" -ne 'Success') { Stop-Failed "domain controller promotion failed: $($r.Message)" }
  Stop-Transcript | Out-Null
  Restart-Computer -Force
  exit 0
}

# Stage 3: build.
if ($meta.domain) {
  # The first boot of a new DC takes minutes before Active Directory answers.
  for ($i = 0; $i -lt 60; $i++) { try { Get-ADDomain -ErrorAction Stop | Out-Null; break } catch { Start-Sleep 10 } }
  try { "domain $((Get-ADDomain -ErrorAction Stop).DNSRoot) is up" } catch { Stop-Failed "Active Directory did not come up after promotion: $_" }
}
if ((Get-MpComputerStatus).IsTamperProtected) { Stop-Failed 'Tamper Protection is on in this template' }
if ($meta.iis) { Install-WindowsFeature Web-Server, Web-Ftp-Server, Web-Mgmt-Console | Out-String }

New-Item -ItemType Directory -Force C:\bf | Out-Null
Copy-Item "$tools\bluefire.exe", "$tools\bluefire-engine.exe" C:\bf\
# Scenarios use packages: {msi_cache: ./installers} (relative to C:\bf\scenario.yaml); C:\bf is deleted after the build.
if (Test-Path "$tools\installers") { Copy-Item "$tools\installers" C:\bf\ -Recurse }
Copy-Item "${scen}:\scenario.yaml" C:\bf\
New-Item -ItemType File -Force C:\bluefire-practice-vm | Out-Null
Set-Content C:\bf\pass.txt $meta.pass
Set-Location C:\bf
# Pipe through PowerShell so the transcript (and Watch-PracticeVm) sees each step as it happens.
.\bluefire.exe build scenario.yaml --seed $meta.seed --apply --debug-pass-file C:\bf\pass.txt 2>&1 | ForEach-Object { "$_" }
$rc = $LASTEXITCODE
Set-Location C:\
Remove-Item C:\bf -Recurse -Force -ErrorAction SilentlyContinue
if ($rc -ne 0) { Stop-Failed "bluefire build exited with $rc (it reverted itself; see above)" }

# Clean up: the launcher, its task, setup leftovers and this log (it lists the answers).
schtasks.exe /delete /tn bf-launch /f | Out-Null
Remove-Item C:\Windows\bf-launch.cmd -Force -ErrorAction SilentlyContinue
Remove-Item C:\Windows\Panther\unattend*.xml, C:\Windows\Panther\Unattend\*.xml -Force -ErrorAction SilentlyContinue
Remove-Item 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\RunMRU' -Recurse -Force -ErrorAction SilentlyContinue
Stop-Transcript | Out-Null
Remove-Item $log -Force
Stop-Computer -Force
