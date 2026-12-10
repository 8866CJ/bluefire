# Runs once at first logon of a TEMPLATE VM (from its answer ISO).
# Bakes in: no sleep, no leftover autologon password, and a startup task that
# runs the Bluefire build automatically whenever the tools CD is attached.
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
schtasks.exe /create /tn bf-launch /sc onstart /delay 0001:00 /ru '{{USER}}' /rp '{{PASSWORD}}' /rl highest /tr C:\Windows\bf-launch.cmd /f

# virtio-win guest tools (from the third CD): SPICE agent for the console clipboard
# (VM display clipboard=vnc) and the QEMU guest agent.
$vt = Get-Volume | Where-Object { $_.DriveLetter -and (Test-Path "$($_.DriveLetter):\virtio-win-guest-tools.exe") } | Select-Object -First 1
if ($vt) { Start-Process "$($vt.DriveLetter):\virtio-win-guest-tools.exe" -ArgumentList '/install', '/quiet', '/norestart' -Wait }
else { Write-Output 'virtio-win CD not found: clipboard and guest agent will not work' }

Stop-Transcript
Remove-Item C:\Windows\Temp\bf-template.log -Force
{{SHUTDOWN}}
