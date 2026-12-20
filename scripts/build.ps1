#!/usr/bin/env pwsh
param(
    [string]$GOOS = "",
    [string]$GOARCH = "",
    [string]$Output = "bin/nsrelay.exe",
    [string]$Version = ""
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

Write-Host "==> 1. Checking file modularity & UI design-system limits"
pwsh -File scripts/check-file-size.ps1
pwsh -File scripts/check-design-rules.ps1

Write-Host "==> 2. Building Vue frontend"
npm --prefix web run build

Write-Host "==> 3. Syncing frontend bundle into internal/webui/dist"
$embedDir = "internal/webui/dist"
Get-ChildItem -Path $embedDir -Force | Where-Object { $_.Name -ne '.gitkeep' } | Remove-Item -Recurse -Force
Copy-Item -Path "web/dist/*" -Destination $embedDir -Recurse -Force

Write-Host "==> 4. Running Go vet & unit tests"
go vet ./...
go test ./...

Write-Host "==> 5. Compiling Go single binary -> $Output"
$outDir = Split-Path -Parent $Output
if ($outDir -and -not (Test-Path $outDir)) { New-Item -ItemType Directory -Path $outDir | Out-Null }

if (-not $Version) {
    $gitTag = (& git describe --tags --exact-match 2>$null)
    if ($LASTEXITCODE -eq 0 -and $gitTag) { $Version = $gitTag.Trim() } else { $Version = "dev" }
}
$commit = (& git rev-parse --short HEAD 2>$null)
if (-not $commit) { $commit = "none" } else { $commit = $commit.Trim() }
$buildTime = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$mod = (& go list -m).Trim()
$ldflags = "-s -w -X $mod/internal/version.Version=$Version -X $mod/internal/version.Commit=$commit -X $mod/internal/version.BuildTime=$buildTime"

$prevGOOS = $env:GOOS
$prevGOARCH = $env:GOARCH
$prevCGO = $env:CGO_ENABLED
try {
    $env:CGO_ENABLED = "0"
    if ($GOOS) { $env:GOOS = $GOOS }
    if ($GOARCH) { $env:GOARCH = $GOARCH }
    go build -trimpath -ldflags="$ldflags" -o $Output ./cmd/nsrelay
} finally {
    $env:GOOS = $prevGOOS
    $env:GOARCH = $prevGOARCH
    $env:CGO_ENABLED = $prevCGO
}

Write-Host "Build complete: $Output (version=$Version commit=$commit)" -ForegroundColor Green
