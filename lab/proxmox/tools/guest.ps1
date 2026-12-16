# Run a PowerShell script file inside a practice VM through the guest agent and print its output.
#   pwsh -File lab/proxmox/tools/guest.ps1 <vmid> <script.ps1> [timeoutSec]
# Read-only diagnosis (build logs, services, files) without opening a console. Never print the student password.
param([int]$Id, [string]$File, [int]$Timeout = 60)
$PSStyle.OutputRendering = 'PlainText'
. (Join-Path (Split-Path $PSScriptRoot) 'pve.ps1')
try { Invoke-PveGuest $Id (Get-Content $File -Raw) $Timeout }
catch { $m = "$_" -replace '_x000D__x000A_', "`n" -replace '<[^>]+>', ''; 'GUEST ERROR: ' + $m.Substring(0, [Math]::Min(1500, $m.Length)) }
