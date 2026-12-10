# Runs once at first logon of a LOCAL (VMware) template VM, from its answer CD.
# Bakes in: no sleep, no leftover autologon password, VMware Tools (clipboard,
# drag and drop, guest operations), and the bf-launch task the host starts with vmrun.
Start-Transcript C:\Windows\Temp\bf-template.log

powercfg /change standby-timeout-ac 0
powercfg /change hibernate-timeout-ac 0
powercfg /change monitor-timeout-ac 0

$wl = 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon'
Set-ItemProperty $wl AutoAdminLogon '0'
Remove-ItemProperty $wl DefaultPassword, AutoLogonCount -ErrorAction SilentlyContinue

# Launcher: if a CD with bftools.txt is present, run its run.ps1 (as student, elevated).
Set-Content C:\Windows\bf-launch.cmd @'
@echo off
for %%d in (D E F G H I) do if exist %%d:\bftools.txt powershell -NoProfile -ExecutionPolicy Bypass -File %%d:\run.ps1
'@ -Encoding ascii
schtasks.exe /create /tn bf-launch /sc onstart /ru '{{USER}}' /rp '{{PASSWORD}}' /rl highest /tr C:\Windows\bf-launch.cmd /f

# VMware Tools from the Workstation tools CD (setup64.exe).
$vt = Get-Volume | Where-Object { $_.DriveLetter -and (Test-Path "$($_.DriveLetter):\setup64.exe") } | Select-Object -First 1
if ($vt) {
  Start-Process "$($vt.DriveLetter):\setup64.exe" -ArgumentList '/S', '/v', '"/qn REBOOT=R ADDLOCAL=ALL"' -Wait
  # setup64.exe hands off to msiexec and returns early: wait until the service really runs,
  # otherwise the shutdown below interrupts the install and Windows rolls it back.
  $end = (Get-Date).AddMinutes(15)
  while (-not ((Get-Service VMTools -ErrorAction SilentlyContinue).Status -eq 'Running') -and (Get-Date) -lt $end) { Start-Sleep 10 }
  while ((Get-Process msiexec -ErrorAction SilentlyContinue | Where-Object { $_.SessionId -eq 0 -or $_.MainWindowTitle -eq '' }).Count -gt 1 -and (Get-Date) -lt $end) { Start-Sleep 10 }
  Start-Sleep 30
  Write-Output "VMware Tools: $((Get-Service VMTools -ErrorAction SilentlyContinue).Status)"
}
else { Write-Output 'VMware Tools CD not found: clipboard and guest operations will not work' }

Stop-Transcript
Remove-Item C:\Windows\Temp\bf-template.log -Force
{{SHUTDOWN}}
