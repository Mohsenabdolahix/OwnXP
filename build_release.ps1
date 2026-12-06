param([string]$Version = '0.12.1')
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
python build.py
python build_preview.py
if (-not $env:SOURCE_ONLY) {
  $tmp = Join-Path $env:TEMP ("ownxp-build-" + [guid]::NewGuid().ToString('N'))
  New-Item -ItemType Directory -Path $tmp | Out-Null
  try {
    go build -o (Join-Path $tmp 'OwnXP.exe') .
    New-Item -ItemType Directory -Path dist -Force | Out-Null
    Compress-Archive -Force -Path (Join-Path $tmp 'OwnXP.exe'), (Join-Path $root 'deliverables\OwnXP-MVP-01-preview.html'), 'Start-OwnXP.cmd','Start-FocusDesk.cmd','Start-Team.cmd','README-fa.txt','README-en.txt','TEAM-README-fa.txt','TEAM-README-en.txt','FONT-NOTICES.txt','CHANGELOG.md','TEST-REPORT.md' -DestinationPath (Join-Path $root ("dist/OwnXP-v$Version-Windows-x64.zip"))
  } finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
  }
}
Write-Host "Build complete"

