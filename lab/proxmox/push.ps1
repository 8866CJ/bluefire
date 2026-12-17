# Pushes the live lab snapshot (the data watch.ps1 shows) to the web dashboard every 60 s.
#   $env:DASH_ACCESS_ID / $env:DASH_ACCESS_SECRET   Cloudflare Access service token (required; never printed)
#   $env:DASH_URL                                   default https://dash.atlhosting.com/api/ingest/bluefire
#   & .\lab\proxmox\push.ps1 [-Once] [-DryRun]      -Once: one push and exit; -DryRun: print the JSON, send nothing
# The Proxmox API token stays in the environment (pvel.ps1 reads it); it is never part of the payload.
param([switch]$Once, [switch]$DryRun, [switch]$NoGuest, [switch]$StatusFile)   # -NoGuest: no guest-agent exec; -StatusFile: build/round/score from file-read of the answer-free status files (lab/proxmox/STATUS.md)
if ($PSVersionTable.PSVersion.Major -lt 7) { & pwsh.exe -NoProfile -File $PSCommandPath @args; exit $LASTEXITCODE }
. (Join-Path $PSScriptRoot 'snapshot.ps1')
$ErrorActionPreference = 'Continue'
$Url = if ($env:DASH_URL) { $env:DASH_URL } else { 'https://dash.atlhosting.com/api/ingest/bluefire' }
# Pinned: the snapshot only ever goes to the dashboard, whatever DASH_URL says.
if (-not $Url.StartsWith('https://dash.atlhosting.com/')) { Write-Host "push.ps1: refusing DASH_URL $Url (only https://dash.atlhosting.com/ is allowed)"; exit 1 }
if (-not $DryRun -and (-not $env:DASH_ACCESS_ID -or -not $env:DASH_ACCESS_SECRET)) {
  Write-Host 'push.ps1: set DASH_ACCESS_ID and DASH_ACCESS_SECRET (the Cloudflare Access service token for the dashboard), then run again.'; exit 1
}
$Every = 60
$PveRetries = 2   # Tailscale down: report it on the next push instead of blocking ~10 min inside Invoke-Pve's retries

while ($true) {
  $t0 = Get-Date
  $s = Get-BfLabSnapshot -NoGuest:$NoGuest -StatusFile:$StatusFile
  # Per-VM Proxmox snapshots (name + snaptime); 'current' is the live state, not a snapshot.
  foreach ($v in $s.vms) {
    $v.snapshots = @()
    if (-not $s.error) {
      try { $v.snapshots = @(Invoke-Pve GET "$(Get-PveNodePath)/qemu/$($v.id)/snapshot" | Where-Object { $_.name -ne 'current' } | ForEach-Object { [ordered]@{ name = $_.name; snaptime = $_.snaptime } }) } catch { }
    }
  }
  $s.as_of = (Get-Date).ToUniversalTime().ToString('o')
  $json = $s | ConvertTo-Json -Depth 8 -Compress
  if ($DryRun) { $s | ConvertTo-Json -Depth 8 }
  else {
    try {
      $h = @{ 'CF-Access-Client-Id' = $env:DASH_ACCESS_ID; 'CF-Access-Client-Secret' = $env:DASH_ACCESS_SECRET }
      $null = Invoke-RestMethod -Method Post -Uri $Url -Headers $h -ContentType 'application/json' -Body $json -MaximumRedirection 0 -TimeoutSec 10
      Write-Host ("{0:HH:mm:ss} pushed {1} VMs" -f (Get-Date), @($s.vms).Count)
    } catch { Write-Host ("{0:HH:mm:ss} push failed: {1}" -f (Get-Date), (("$($_.Exception.Message)" -split "`n")[0])) }
  }
  # Later: poll /api/actions here (start/stop/revert requested from the dashboard) and run them before the next push.
  if ($Once) { break }
  Start-Sleep -Seconds ([Math]::Max(1, $Every - ((Get-Date) - $t0).TotalSeconds))
}
