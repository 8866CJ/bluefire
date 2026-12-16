# Copy changed hardening scripts from a local cp-linux-hardening checkout into a round's downloaded scripts folder
# in the guest, to prove an UNPUSHED fix before committing it. Run it after Start-PveRound has finished (the round's
# own download must be done, or it overwrites the overlay) and before Invoke-PveRun.
#   pwsh -File lab/proxmox/tools/overlay.ps1 <vm name> CyberPatriot-Toolkit.ps1,CP-Extras.ps1,Forensics-Report.ps1
# Each file is checked by SHA-256 in the guest. Temp chunk names are unique per call: an agent file-open that timed
# out can keep a temp file locked in the guest ("being used by another process") for good.
param([string]$Name, [string[]]$Files, [string]$Repo = (Join-Path $HOME 'cp-linux-hardening'))
$PSStyle.OutputRendering = 'PlainText'
. (Join-Path (Split-Path $PSScriptRoot) 'pve.ps1')
$id = (Get-PveVm $Name).vmid
foreach ($f in $Files) {
  $src = Join-Path $Repo "windows/$f"
  $b64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes($src))
  $tmp = "C:\Windows\Temp\ovl-$($f -replace '\W','_')-$(Get-Random)"
  $n = 0
  for ($i = 0; $i -lt $b64.Length; $i += 45000) { Write-PveGuestFile $id "$tmp.$n" $b64.Substring($i, [Math]::Min(45000, $b64.Length - $i)); $n++ }
  $hash = (Get-FileHash $src -Algorithm SHA256).Hash
  Invoke-PveGuest $id @"
`$w = (Get-ChildItem C:\Users\*\Desktop\$CpDir -Directory | Select-Object -First 1).FullName
`$s = -join (0..$($n - 1) | ForEach-Object { Get-Content "$tmp.`$_" -Raw })
[IO.File]::WriteAllBytes("`$w\$f", [Convert]::FromBase64String(`$s.Trim()))
Remove-Item "$tmp.*" -Force
`$h = (Get-FileHash "`$w\$f" -Algorithm SHA256).Hash
if (`$h -ne '$hash') { throw "hash mismatch for $f" }
"overlaid $f (`$h)"
"@ 120
}
