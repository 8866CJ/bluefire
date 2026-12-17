# Bluefire practice VMs on this laptop with VMware Workstation.  PowerShell 7:
#   . .\lab\local\local.ps1
#   One-time:   New-LocalTemplate ws2022 ; New-LocalTemplate win11   (then Complete-LocalTemplate each)
#   Each image: New-LocalPracticeVm windows11-tax-hard -Seed 42
$ErrorActionPreference = 'Stop'
$LocalDir = $PSScriptRoot
$LabDir   = Split-Path $LocalDir
$RepoDir  = Split-Path $LabDir
# BF_VMROOT wins; else D:\BluefireVMs on Windows when D: exists (Join-Path throws on a missing drive), else ~/BluefireVMs.
$VmRoot   = if ($env:BF_VMROOT) { $env:BF_VMROOT } elseif ($IsWindows -and (Test-Path 'D:\')) { 'D:\BluefireVMs' } else { Join-Path $HOME 'BluefireVMs' }
$IsoDir   = Join-Path $VmRoot 'iso'   # created on first use (New-IsoFromFolder), so loading this file writes nothing
$BfExe    = if ($IsWindows) { "$RepoDir\dist\windows\bluefire.exe" } else { Join-Path $RepoDir 'dist/linux/bluefire' }   # the bluefire CLI that runs on this host
$VmwDir   = 'C:\Program Files\VMware\VMware Workstation'
$Vmrun    = "$VmwDir\vmrun.exe"
$VDisk    = "$VmwDir\vmware-vdiskmanager.exe"
$ToolsIso = "$VmwDir\windows.iso"
$OsIso    = @{ win11 = Join-Path $IsoDir 'win11.iso'; ws2022 = Join-Path $IsoDir 'ws2022-eval.iso' }
$OsImage  = @{ win11 = @('/IMAGE/NAME', 'Windows 11 Pro'); ws2022 = @('/IMAGE/INDEX', '2') }   # 2 = Standard Evaluation (Desktop Experience)
$GuestOs  = @{ win11 = 'windows11-64'; ws2022 = 'windows2019srvNext-64' }
$TplDisk  = @{ win11 = 40; ws2022 = 32 }
$TplName  = @{ win11 = 'tpl-win11'; ws2022 = 'tpl-ws2022' }
$Win11Key = 'VK7JG-NPHTM-C97JM-9MPGT-T3V66'   # Microsoft's public generic install key for Pro (does not activate)
$TplUser  = 'student'
$StateFile = Join-Path $LocalDir 'vms.json'

# ---------- state: student password, templates, practice VMs ----------
function Get-LocalState {
  if (Test-Path $StateFile) { return Get-Content $StateFile -Raw | ConvertFrom-Json -AsHashtable }
  $w = 'Cedar', 'Harbor', 'Lantern', 'Meadow', 'Quartz', 'Willow', 'Ember', 'Falcon', 'Copper', 'Thistle'
  $s = @{ studentPassword = '{0}-{1}-{2}' -f (Get-Random $w), (Get-Random $w), (Get-Random -Minimum 1000 -Maximum 9999); templates = @{}; vms = @{} }
  $s | ConvertTo-Json -Depth 5 | Set-Content $StateFile; $s
}
function Save-LocalState($s) { $s | ConvertTo-Json -Depth 5 | Set-Content $StateFile }

# ---------- VMware helpers ----------
function Invoke-Vmrun {
  $out = & $Vmrun -T ws @args 2>&1
  if ($LASTEXITCODE) { throw "vmrun $($args[0]) failed: $out" }
  $out
}
function Start-Vm([string]$Vmx) {
  # Open + power on in the Workstation app (detached): a vmrun "start" can be powered off again when that vmrun process ends.
  Start-Process (Join-Path $VmwDir 'vmware.exe') -ArgumentList '-x', "`"$Vmx`""
  $end = (Get-Date).AddMinutes(2); while ((Get-VmPowerState $Vmx) -ne 'running' -and (Get-Date) -lt $end) { Start-Sleep 5 }
}
function Get-VmPowerState([string]$Vmx) { if ((Invoke-Vmrun list) -match [regex]::Escape($Vmx)) { 'running' } else { 'off' } }
function Wait-VmOff([string]$Vmx, [int]$Minutes) {
  $end = (Get-Date).AddMinutes($Minutes)
  while ((Get-VmPowerState $Vmx) -eq 'running') { if ((Get-Date) -gt $end) { return $false }; Start-Sleep 20 }
  $true
}
function Set-VmxValues([string]$Vmx, [hashtable]$Values) {
  # Edit a powered-off VM's .vmx: set keys (value $null removes the key).
  $lines = Get-Content $Vmx | Where-Object { $k = ($_ -split '\s*=\s*', 2)[0].Trim(); -not $Values.ContainsKey($k) }
  foreach ($k in $Values.Keys) { if ($null -ne $Values[$k]) { $lines += "$k = `"$($Values[$k])`"" } }
  Set-Content $Vmx $lines -Encoding utf8
}
function Invoke-InGuest([string]$Vmx, [string]$Program, [string]$Arguments, [switch]$NoWait) {
  $pw = (Get-LocalState).studentPassword
  $a = @('-gu', $TplUser, '-gp', $pw, 'runProgramInGuest', $Vmx)
  if ($NoWait) { $a += '-noWait' }
  Invoke-Vmrun @a $Program $Arguments
}
function Wait-GuestTools([string]$Vmx, [int]$Minutes = 15) {
  $end = (Get-Date).AddMinutes($Minutes)
  do { $s = try { "$(Invoke-Vmrun checkToolsState $Vmx)".Trim() } catch { 'unknown' }; if ($s -eq 'running') { return $true }; Start-Sleep 10 } until ((Get-Date) -gt $end)
  $false
}
function New-IsoFromFolder([string]$Dir, [string]$Out, [string]$Label) {
  New-Item -ItemType Directory -Force (Split-Path $Out) | Out-Null
  if (-not $IsWindows) {
    $x = & xorriso -as mkisofs -iso-level 3 -J -joliet-long -R -V $Label -o $Out $Dir 2>&1
    if ($LASTEXITCODE) { throw "xorriso failed for $Out : $($x | Out-String)" }
    return
  }
  & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $LabDir 'make-iso.ps1') -Source $Dir -Out $Out -Label $Label
  if ($LASTEXITCODE) { throw "make-iso failed for $Out" }
}
function New-VmxFile([string]$Path, [string]$Name, [string]$Os, [string]$Disk, [string[]]$Cds) {
  $v = [ordered]@{
    '.encoding' = 'UTF-8'; 'config.version' = '8'; 'virtualHW.version' = '21'; 'displayName' = $Name; 'guestOS' = $GuestOs[$Os]
    'firmware' = 'efi'; 'uefi.secureBoot.enabled' = 'FALSE'; 'memsize' = '4096'; 'numvcpus' = '2'; 'cpuid.coresPerSocket' = '2'
    'sata0.present' = 'TRUE'; 'sata0:0.present' = 'TRUE'; 'sata0:0.fileName' = $Disk
    'ethernet0.present' = 'TRUE'; 'ethernet0.connectionType' = 'nat'; 'ethernet0.virtualDev' = 'e1000e'; 'ethernet0.addressType' = 'generated'
    'usb_xhci.present' = 'TRUE'; 'tools.syncTime' = 'FALSE'
    # PCIe slots: e1000e (and xHCI) need them or the VM refuses to start
    'pciBridge0.present' = 'TRUE'
    'pciBridge4.present' = 'TRUE'; 'pciBridge4.virtualDev' = 'pcieRootPort'; 'pciBridge4.functions' = '8'
    'pciBridge5.present' = 'TRUE'; 'pciBridge5.virtualDev' = 'pcieRootPort'; 'pciBridge5.functions' = '8'
    'pciBridge6.present' = 'TRUE'; 'pciBridge6.virtualDev' = 'pcieRootPort'; 'pciBridge6.functions' = '8'
    'pciBridge7.present' = 'TRUE'; 'pciBridge7.virtualDev' = 'pcieRootPort'; 'pciBridge7.functions' = '8'
    'isolation.tools.copy.disable' = 'FALSE'; 'isolation.tools.paste.disable' = 'FALSE'; 'isolation.tools.dnd.disable' = 'FALSE'
  }
  $i = 1; foreach ($cd in $Cds) { $v["sata0:$i.present"] = 'TRUE'; $v["sata0:$i.deviceType"] = 'cdrom-image'; $v["sata0:$i.fileName"] = $cd; $i++ }
  Set-Content $Path (($v.GetEnumerator() | ForEach-Object { "$($_.Key) = `"$($_.Value)`"" }) -join "`n") -Encoding utf8
}
function Clear-VmCds([string]$Vmx) { Set-VmxValues $Vmx @{ 'sata0:1.present' = 'FALSE'; 'sata0:2.present' = 'FALSE'; 'sata0:3.present' = 'FALSE' } }

# ---------- one-time: templates ----------
function New-LocalTemplate([ValidateSet('win11', 'ws2022')][string]$Os) {
  if (-not (Test-Path $OsIso[$Os])) { throw "Put the $Os ISO at $($OsIso[$Os]) first" }
  $s = Get-LocalState; $pw = $s.studentPassword; $esc = { [System.Security.SecurityElement]::Escape($args[0]) }
  $dir = Join-Path $VmRoot $TplName[$Os]; if (Test-Path $dir) { throw "$dir already exists" }; New-Item -ItemType Directory $dir | Out-Null
  $tmp = Join-Path ([IO.Path]::GetTempPath()) "bf-ans-$Os"; Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $tmp | Out-Null
  $pe = if ($Os -eq 'win11') { $i = 0; ('BypassTPMCheck', 'BypassSecureBootCheck', 'BypassRAMCheck', 'BypassStorageCheck', 'BypassCPUCheck' | ForEach-Object { $i++; "<RunSynchronousCommand wcm:action=`"add`"><Order>$i</Order><Path>reg add HKLM\SYSTEM\Setup\LabConfig /v $_ /t REG_DWORD /d 1 /f</Path></RunSynchronousCommand>" }) -join '' } else { '' }
  $pk = if ($Os -eq 'win11') { "<ProductKey><Key>$Win11Key</Key><WillShowUI>OnError</WillShowUI></ProductKey>" } else { '' }
  (Get-Content (Join-Path $LabDir 'autounattend.template.xml') -Raw).
    Replace('{{PE_COMMANDS}}', $(if ($pe) { "<RunSynchronous>$pe</RunSynchronous>" } else { '' })).Replace('{{PRODUCT_KEY}}', $pk).
    Replace('{{IMAGE_KEY}}', $OsImage[$Os][0]).Replace('{{IMAGE_NAME}}', $OsImage[$Os][1]).Replace('{{HOST}}', $TplName[$Os].ToUpper()).
    Replace('{{USER}}', $TplUser).Replace('{{PASSWORD}}', (& $esc $pw)).Replace('{{ADMIN_PASSWORD}}', (& $esc $pw)) | Set-Content "$tmp\autounattend.xml" -Encoding utf8
  (Get-Content (Join-Path $LocalDir 'template-setup.ps1') -Raw).Replace('{{USER}}', $TplUser).Replace('{{PASSWORD}}', $pw.Replace("'", "''")).
    Replace('{{SHUTDOWN}}', $(if ($Os -eq 'win11') { '# Win 11 stays logged in so Tamper Protection can be switched off' } else { 'Stop-Computer -Force' })) |
    Set-Content "$tmp\bf-setup.ps1" -Encoding utf8   # the answer file's first-logon command runs bf-setup.ps1
  $ans = Join-Path $dir 'answer.iso'; New-IsoFromFolder $tmp $ans 'BFSETUP'; Remove-Item $tmp -Recurse -Force

  & $VDisk -c -s "$($TplDisk[$Os])GB" -a ide -t 0 (Join-Path $dir 'disk.vmdk') | Out-Null
  if ($LASTEXITCODE) { throw 'vmware-vdiskmanager failed' }
  $vmx = Join-Path $dir "$($TplName[$Os]).vmx"
  New-VmxFile $vmx $TplName[$Os] $Os 'disk.vmdk' @($OsIso[$Os], $ans, $ToolsIso)
  Start-Vm $vmx
  $s.templates[$Os] = @{ vmx = $vmx; ready = $false }; Save-LocalState $s
  "$($TplName[$Os]) is starting in the VMware window. Click into it and press a key at 'Press any key to boot from CD'." +
    $(if ($Os -eq 'win11') { "`nWin 11: click 'I don't have a product key' when Setup asks. When it reaches the desktop, turn Tamper Protection off (Windows Security), then run Complete-LocalTemplate win11." }
      else { "`nIt installs by itself (~20 min) and powers off; then run Complete-LocalTemplate ws2022." })
}

function Complete-LocalTemplate([ValidateSet('win11', 'ws2022')][string]$Os) {
  $s = Get-LocalState; $vmx = $s.templates[$Os].vmx
  if ((Get-VmPowerState $vmx) -eq 'running') { Invoke-Vmrun stop $vmx soft | Out-Null; if (-not (Wait-VmOff $vmx 10)) { throw "$vmx did not power off" } }
  Clear-VmCds $vmx
  Remove-Item (Join-Path (Split-Path $vmx) 'answer.iso') -ErrorAction SilentlyContinue   # holds the student password
  Invoke-Vmrun snapshot $vmx base | Out-Null
  $s.templates[$Os].ready = $true; Save-LocalState $s
  "$($TplName[$Os]) is ready (snapshot 'base'); practice VMs are linked clones of it. Don't start the template again."
}

# ---------- per image ----------
function Get-ToolsIso {
  # Tools CD (bluefire + run.ps1 + installers\ for packages.msi_cache), rebuilt only when its contents change.
  $files = "$RepoDir\dist\windows\bluefire.exe", "$RepoDir\dist\windows\bluefire-engine.exe", (Join-Path $LabDir 'fast\run.ps1')
  $inst = @(Get-ChildItem "$RepoDir\installers" -File -ErrorAction SilentlyContinue | Sort-Object Name)
  $h = (@($files | ForEach-Object { (Get-FileHash $_).Hash }) + @($inst | ForEach-Object { "$($_.Name):$($_.Length)" })) -join ''
  $h = (Get-FileHash -InputStream ([IO.MemoryStream]::new([Text.Encoding]::UTF8.GetBytes($h)))).Hash.Substring(0, 8).ToLower()
  $iso = Join-Path $IsoDir "bf-tools-$h.iso"
  if (-not (Test-Path $iso)) {
    $dir = Join-Path ([IO.Path]::GetTempPath()) 'bf-tools-cd'; Remove-Item $dir -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $dir | Out-Null
    Copy-Item $files $dir; Set-Content "$dir\bftools.txt" 'Bluefire tools CD'
    if ($inst) { New-Item -ItemType Directory "$dir\installers" | Out-Null; Copy-Item $inst.FullName "$dir\installers" }
    New-IsoFromFolder $dir $iso 'BFTOOLS'; Remove-Item $dir -Recurse -Force
  }
  $iso
}

function New-LocalPracticeVm {
  param([Parameter(Mandatory)][string]$Scenario, [int]$Seed = (Get-Random -Minimum 1 -Maximum 99999), [string]$Name, [int]$TimeoutMinutes = 90)
  $src = "$RepoDir\scenarios\$Scenario.yaml"; if (-not (Test-Path $src)) { throw "no scenario $src" }
  if (-not $Name) { $Name = "bf-$($Scenario -replace '^(windows\d+|winserver\d+)-','' -replace '-(hard|medium|easy)$','')-s$Seed" }
  $yaml = Get-Content $src -Raw
  $os = if ($yaml -match 'os:\s*windows-server') { 'ws2022' } elseif ($yaml -match 'os:\s*windows') { 'win11' } else { throw 'only Windows scenarios use the templates' }
  $s = Get-LocalState; $tpl = $s.templates[$os]
  if (-not $tpl.ready) { throw "template for $os is not ready: New-LocalTemplate $os, then Complete-LocalTemplate $os" }
  $dir = Join-Path $VmRoot $Name; if (Test-Path $dir) { throw "$dir already exists" }

  # Scenario CD: scenario (login = student), seed, coach passphrase, hostname. Also writes the answer key.
  $yaml = $yaml -replace '(?m)^you:.*$', "you: {name: $TplUser}"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) "bf-scen-$Name"; Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $tmp | Out-Null
  Set-Content "$tmp\scenario.yaml" $yaml -NoNewline
  $bf = "$RepoDir\dist\windows\bluefire.exe"
  & $bf validate "$tmp\scenario.yaml"; if ($LASTEXITCODE) { throw 'scenario does not validate' }
  New-Item -ItemType Directory -Force "$RepoDir\coach-keys" | Out-Null
  & $bf key "$tmp\scenario.yaml" --seed $Seed --format html > "$RepoDir\coach-keys\$Name.key.html"
  & $bf readme "$tmp\scenario.yaml" --seed $Seed --format html > "$RepoDir\coach-keys\$Name.readme.html"
  $pass = [guid]::NewGuid().ToString('N')
  $hostname = ('BF-' + ($Name -replace '^bf-', '' -replace '[^A-Za-z0-9-]', '')).ToUpper(); $hostname = $hostname.Substring(0, [Math]::Min(15, $hostname.Length)).TrimEnd('-')
  @{ seed = $Seed; pass = $pass; hostname = $hostname; iis = [bool]($yaml -match 'critical:\s*\[[^\]]*\b(iis|ftp)\b'); domain = $(if ($yaml -match '(?m)^domain:\s*["'']?([A-Za-z0-9.-]+)') { $Matches[1] } else { '' }) } | ConvertTo-Json | Set-Content "$tmp\meta.json"
  New-Item -ItemType Directory $dir | Out-Null
  $scenIso = Join-Path $dir 'scenario.iso'; New-IsoFromFolder $tmp $scenIso 'BFSCEN'; Remove-Item $tmp -Recurse -Force

  # Linked clone of the template's 'base' snapshot, with the tools + scenario CDs.
  $vmx = Join-Path $dir "$Name.vmx"
  Invoke-Vmrun clone $tpl.vmx $vmx linked -snapshot=base "-cloneName=$Name" | Out-Null
  Set-VmxValues $vmx @{ 'sata0:1.present' = 'TRUE'; 'sata0:1.deviceType' = 'cdrom-image'; 'sata0:1.fileName' = (Get-ToolsIso)
                       'sata0:2.present' = 'TRUE'; 'sata0:2.deviceType' = 'cdrom-image'; 'sata0:2.fileName' = $scenIso; 'sata0:3.present' = 'FALSE' }
  $s = Get-LocalState; $s.vms[$Name] = @{ vmx = $vmx; scenario = $Scenario; seed = $Seed; login = $TplUser; coachDebugPassphrase = $pass; key = "coach-keys\$Name.key.html"; status = 'building' }; Save-LocalState $s
  Start-Vm $vmx
  "$Name starting (seed $Seed)..."

  # The build task: run 1 renames + reboots, run 2 builds and powers off.
  Resume-LocalPracticeVm $Name $TimeoutMinutes
}

function Start-GuestTask([string]$Vmx) {
  # 'schtasks /run' exits 1 when the task is already running (the startup trigger often fires by itself): that's fine.
  try { Invoke-InGuest $Vmx 'C:\Windows\System32\schtasks.exe' '/run /tn bf-launch' | Out-Null } catch { }
}

function Resume-LocalPracticeVm([string]$Name, [int]$TimeoutMinutes = 90) {
  # Drive (or pick back up) a build: run 1 renames + reboots, run 2 builds and powers off; then finish it.
  $vmx = (Get-LocalState).vms[$Name].vmx
  if ((Get-VmPowerState $vmx) -eq 'running') {
    if (-not (Wait-GuestTools $vmx 15)) { return "$Name : VMware Tools never came up; look at the VMware window" }
    Start-GuestTask $vmx
    Start-Sleep 120   # rename + reboot
    if ((Get-VmPowerState $vmx) -eq 'running' -and (Wait-GuestTools $vmx 15)) { Start-Sleep 30; Start-GuestTask $vmx }
    "$Name building (lock screen is normal; Windows 11 takes ~30 min)..."
  }
  Complete-LocalPracticeVm $Name $TimeoutMinutes
}

function Complete-LocalPracticeVm([string]$Name, [int]$TimeoutMinutes = 90) {
  # Wait for the build to power off, then remove the CDs and take the 'practice' snapshot.
  $s = Get-LocalState; $v = $s.vms[$Name]; $vmx = $v.vmx
  if (-not (Wait-VmOff $vmx $TimeoutMinutes)) { return "$Name still running after $TimeoutMinutes min: run Watch-LocalPracticeVm $Name" }
  Clear-VmCds $vmx
  Remove-Item (Join-Path (Split-Path $vmx) 'scenario.iso') -ErrorAction SilentlyContinue   # it holds the answers
  Invoke-Vmrun snapshot $vmx practice | Out-Null
  $s = Get-LocalState; $s.vms[$Name].status = 'ready'; Save-LocalState $s
  "DONE: $Name is off with snapshot 'practice'. Log in as $TplUser; key in coach-keys\$Name.key.html"
}

function Complete-AllLocalPracticeVms { foreach ($n in (Get-LocalState).vms.Keys) { if ((Get-LocalState).vms[$n].status -ne 'ready') { Complete-LocalPracticeVm $n 1 } } }

function Watch-LocalPracticeVm([string]$Name, [int]$Lines = 12) {
  $vmx = (Get-LocalState).vms[$Name].vmx
  "$Name : $(Get-VmPowerState $vmx)"
  $out = Join-Path ([IO.Path]::GetTempPath()) "bf-build-$Name.log"
  $pw = (Get-LocalState).studentPassword
  & $Vmrun -T ws -gu $TplUser -gp $pw copyFileFromGuestToHost $vmx 'C:\Windows\Temp\bf-build.log' $out 2>&1 | Out-Null
  if (Test-Path $out) { Get-Content $out -Tail $Lines | Where-Object { $_ -and $_ -notmatch '^\*+$|Version:|PSEdition' }; Remove-Item $out } else { '(no build log yet)' }
}

function Register-LocalTemplate([ValidateSet('win11', 'ws2022')][string]$Os, [string]$Vmx, [string]$StudentPassword) {
  # For a template you built by hand in VMware (see LOCAL.md): powered off, snapshot named 'base',
  # local admin 'student' with this password, VMware Tools, Tamper Protection off, bf-launch task.
  if (-not (Test-Path $Vmx)) { throw "no $Vmx" }
  if ((Invoke-Vmrun listSnapshots $Vmx) -notcontains 'base') { throw "take a snapshot named 'base' first (VM > Snapshot > Take Snapshot)" }
  $s = Get-LocalState; if ($StudentPassword) { $s.studentPassword = $StudentPassword }
  $s.templates[$Os] = @{ vmx = $Vmx; ready = $true }; Save-LocalState $s
  "registered $Vmx as the $Os template"
}

function New-LocalScenarioIso([string]$Scenario, [int]$Seed = (Get-Random -Minimum 1 -Maximum 99999), [string]$Name) {
  # Only the scenario CD + answer key, for building a VM by hand. Returns the ISO path.
  if (-not $Name) { $Name = "bf-$($Scenario -replace '^(windows\d+|winserver\d+)-','' -replace '-(hard|medium|easy)$','')-s$Seed" }
  $yaml = (Get-Content "$RepoDir\scenarios\$Scenario.yaml" -Raw) -replace '(?m)^you:.*$', "you: {name: $TplUser}"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) "bf-scen-$Name"; Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $tmp | Out-Null
  Set-Content "$tmp\scenario.yaml" $yaml -NoNewline
  $bf = "$RepoDir\dist\windows\bluefire.exe"
  & $bf validate "$tmp\scenario.yaml"; if ($LASTEXITCODE) { throw 'scenario does not validate' }
  & $bf key "$tmp\scenario.yaml" --seed $Seed --format html > "$RepoDir\coach-keys\$Name.key.html"
  $pass = [guid]::NewGuid().ToString('N')
  $hostname = ('BF-' + ($Name -replace '^bf-', '' -replace '[^A-Za-z0-9-]', '')).ToUpper(); $hostname = $hostname.Substring(0, [Math]::Min(15, $hostname.Length)).TrimEnd('-')
  @{ seed = $Seed; pass = $pass; hostname = $hostname; iis = [bool]($yaml -match 'critical:\s*\[[^\]]*\b(iis|ftp)\b'); domain = $(if ($yaml -match '(?m)^domain:\s*["'']?([A-Za-z0-9.-]+)') { $Matches[1] } else { '' }) } | ConvertTo-Json | Set-Content "$tmp\meta.json"
  $iso = Join-Path $IsoDir "scenario-$Name.iso"; New-IsoFromFolder $tmp $iso 'BFSCEN'; Remove-Item $tmp -Recurse -Force
  "scenario CD: $iso"; "tools CD:    $(Get-ToolsIso)"; "answer key:  coach-keys\$Name.key.html"; "coach debug passphrase: $pass"
}

function Get-LocalVms {
  $s = Get-LocalState; $running = "$(Invoke-Vmrun list)"
  foreach ($k in $s.templates.Keys) { [pscustomobject]@{ Name = "template $k"; Status = $(if ($s.templates[$k].ready) { 'ready' } else { 'installing' }); On = $running -match [regex]::Escape($s.templates[$k].vmx); Vmx = $s.templates[$k].vmx } }
  foreach ($k in $s.vms.Keys) { [pscustomobject]@{ Name = $k; Status = $s.vms[$k].status; On = $running -match [regex]::Escape($s.vms[$k].vmx); Vmx = $s.vms[$k].vmx } }
}

function Remove-LocalPracticeVm([string]$Name) {
  # Deletes the practice VM's files (not the template) and forgets it.
  $s = Get-LocalState; $vmx = $s.vms[$Name].vmx; if (-not $vmx) { throw "no practice VM $Name" }
  if ((Get-VmPowerState $vmx) -eq 'running') { Invoke-Vmrun stop $vmx hard | Out-Null }
  try { Invoke-Vmrun deleteVM $vmx | Out-Null }
  catch {
    # "Insufficient permissions" = the VM's tab is still open in Workstation (it holds the .vmx lock even when off).
    # With no VM running, closing the Workstation window releases every tab lock and loses nothing.
    if ("$_" -notmatch 'Insufficient permissions' -or "$(Invoke-Vmrun list)" -match '\.vmx') { throw }
    "closing VMware Workstation (no VM running) to release $Name's tab lock"
    Get-Process vmware -ErrorAction SilentlyContinue | ForEach-Object { [void]$_.CloseMainWindow() }
    $end = (Get-Date).AddSeconds(20); while ((Get-Process vmware -ErrorAction SilentlyContinue) -and (Get-Date) -lt $end) { Start-Sleep 1 }
    Get-Process vmware -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep 2
    Invoke-Vmrun deleteVM $vmx | Out-Null
  }
  Remove-Item (Split-Path $vmx) -Recurse -Force -ErrorAction SilentlyContinue
  $s.vms.Remove($Name); Save-LocalState $s
  "deleted $Name"
}

function Start-PracticeRound([string]$Name) {
  # Roll back to the clean snapshot and open it.
  $vmx = (Get-LocalState).vms[$Name].vmx
  if ((Get-VmPowerState $vmx) -eq 'running') { Invoke-Vmrun stop $vmx hard | Out-Null }
  Invoke-Vmrun revertToSnapshot $vmx practice | Out-Null
  Start-Vm $vmx
  "$Name reset to 'practice' and started. Log in as $TplUser (password in lab\local\vms.json)."
}
