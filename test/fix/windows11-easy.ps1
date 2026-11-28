# Reference fix script for scenarios/windows11-easy.yaml (any seed).
# It deletes accounts and changes security settings, so it refuses to run
# anywhere except a Bluefire practice machine.
if (-not (Test-Path C:\bluefire-practice-vm)) { Write-Error "not a Bluefire practice machine; refusing to run"; exit 1 }
$ErrorActionPreference = 'Continue'
$auth   = @('kestrel','orla','tobias','mina','pavel')
$admins = @('kestrel','orla')

# Forensics first: decode the note and type the answer.
$note = Get-ChildItem C:\Users\*\Documents\note-for-monday.txt -ErrorAction SilentlyContinue | Select-Object -First 1
$q = Get-ChildItem 'C:\Users\*\Desktop\Forensics Question 1.txt' -ErrorAction SilentlyContinue | Select-Object -First 1
if ($note -and $q) {
  $text = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String((Get-Content $note.FullName -Raw).Trim()))
  Add-Content -Path $q.FullName -Value "ANSWER: $text"
}

# Accounts: remove ordinary accounts that are not on the list (never built-ins or whoever runs this).
Get-LocalUser | Where-Object { [int]($_.SID.Value.Split('-')[-1]) -ge 1000 -and $auth -notcontains $_.Name -and $_.Name -ne $env:USERNAME -and $_.Description -eq '' } |
  ForEach-Object { net user $_.Name /delete | Out-Null }
foreach ($u in $auth) { if ($admins -notcontains $u) { net localgroup Administrators $u /delete 2>$null | Out-Null } }
net user Guest /active:no | Out-Null

# Policy.
Set-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System' EnableLUA 1
Set-NetFirewallProfile -All -Enabled True
$inf = "$env:TEMP\bf-fix.inf"
"[Unicode]`r`nUnicode=yes`r`n[System Access]`r`nMinimumPasswordLength = 12`r`nPasswordComplexity = 1`r`nLockoutBadCount = 5`r`n[Version]`r`nsignature=`"`$CHICAGO`$`"`r`nRevision=1`r`n" | Set-Content $inf -Encoding Unicode
secedit /configure /db "$env:TEMP\bf-fix.sdb" /cfg $inf /areas SECURITYPOLICY /quiet
auditpol /set /subcategory:"Logon" /success:enable /failure:enable | Out-Null
Set-MpPreference -DisableRealtimeMonitoring $false
New-Item 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' -Force | Out-Null
Set-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' EnableSmartScreen 1

# Services, software, persistence, files.
Stop-Service RemoteRegistry -Force -ErrorAction SilentlyContinue
Set-Service RemoteRegistry -StartupType Disabled
Disable-WindowsOptionalFeature -Online -FeatureName TelnetClient -NoRestart | Out-Null
Remove-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Run' WindowsHealthSvc -ErrorAction SilentlyContinue
Remove-Item C:\ProgramData\WindowsHealthSvc.cmd -ErrorAction SilentlyContinue
Get-ChildItem C:\Users\*\Music\*.mp3, C:\Users\*\Videos\*.mp4 -ErrorAction SilentlyContinue | Remove-Item -Force
exit 0
