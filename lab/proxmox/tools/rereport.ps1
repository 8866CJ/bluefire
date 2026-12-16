# Run Forensics-Report.ps1 again as the student (e.g. after overlay.ps1) and print the new report.
#   pwsh -File lab/proxmox/tools/rereport.ps1 <vm name>
# Each call uses a new job tag: a tag whose files are still locked in the guest would fail.
param([string]$Name)
$PSStyle.OutputRendering = 'PlainText'
. (Join-Path (Split-Path $PSScriptRoot) 'pve.ps1')
$id = (Get-PveVm $Name).vmid
$tag = "report$(Get-Random -Maximum 99999)"
Start-PveStudentJob $id $tag "cd `$HOME\Desktop\$CpDir; powershell -ExecutionPolicy Bypass -File .\Forensics-Report.ps1"
$null = Wait-PveStudentJob $id $tag 40
Invoke-PveGuest $id 'Get-Content (Get-ChildItem C:\Users\*\Desktop\Forensics-Report-*.txt | Sort-Object LastWriteTime | Select-Object -Last 1).FullName -Raw -Encoding utf8; Get-Process notepad -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; exit 0' 120
