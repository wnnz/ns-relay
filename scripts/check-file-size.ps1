#!/usr/bin/env pwsh
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$limits = @{
    '.go'  = 300
    '.vue' = 280
    '.ts'  = 250
    '.css' = 250
}

$roots = @('cmd', 'internal', 'web/src')
$violations = @()
$checked = 0

foreach ($root in $roots) {
    if (-not (Test-Path $root)) { continue }
    $files = Get-ChildItem -Path $root -Recurse -File
    foreach ($file in $files) {
        $rel = [System.IO.Path]::GetRelativePath((Get-Location).Path, $file.FullName).Replace('\', '/')
        if ($rel -like 'web/src/components/ui/*') { continue }
        if ($rel -like 'internal/webui/dist/*') { continue }
        if ($rel -like '*/testdata/*') { continue }
        if ($rel -like '*_test.go') { continue }

        $ext = $file.Extension.ToLowerInvariant()
        if (-not $limits.ContainsKey($ext)) { continue }

        $checked++
        $lines = @(Get-Content -Path $file.FullName).Count
        $max = $limits[$ext]
        if ($lines -gt $max) {
            $violations += [PSCustomObject]@{
                File  = $rel
                Lines = $lines
                Limit = $max
            }
        }
    }
}

Write-Host "Checked $checked source files against modularity line limits."
if ($violations.Count -gt 0) {
    Write-Host "File size limit violations found:" -ForegroundColor Red
    $violations | Format-Table -AutoSize
    exit 1
}

Write-Host "All source files passed modularity line-count checks." -ForegroundColor Green
