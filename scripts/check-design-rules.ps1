#!/usr/bin/env pwsh
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$roots = @('web/src/views', 'web/src/components')
$violations = @()
$checked = 0

function Add-Violation {
    param([string]$File, [int]$Line, [string]$Rule, [string]$Hint)
    $script:violations += [PSCustomObject]@{
        File = "${File}:${Line}"
        Rule = $Rule
        Hint = $Hint
    }
}

foreach ($root in $roots) {
    if (-not (Test-Path $root)) { continue }
    $files = Get-ChildItem -Path $root -Recurse -File -Include *.vue, *.ts
    foreach ($file in $files) {
        $rel = [System.IO.Path]::GetRelativePath((Get-Location).Path, $file.FullName).Replace('\', '/')
        if ($rel -like 'web/src/components/ui/*') { continue }

        $checked++
        $lines = Get-Content -Path $file.FullName
        for ($i = 0; $i -lt $lines.Count; $i++) {
            $ln = $i + 1
            $text = $lines[$i]

            if ($text -cmatch '\brounded-3xl\b') {
                Add-Violation $rel $ln 'NO_ROUNDED_3XL' '外层容器统一使用 rounded-2xl (16px)'
            }

            if ($text -cmatch '<select\b') {
                Add-Violation $rel $ln 'NO_NATIVE_SELECT' '禁止原生 <select>，请改用 GlassSelect.vue'
            }

            if (($text -cmatch '\bglass-bar\b') -and ($rel -notlike 'web/src/components/layout/*')) {
                Add-Violation $rel $ln 'USE_PAGE_HEADER' '页面/业务组件禁止手写 glass-bar，请复用 PageHeader.vue'
            }

            if ($text -cmatch '\brounded-full\b') {
                $isAmbient = ($rel -eq 'web/src/components/layout/AmbientBackdrop.vue')
                $isDot = ($text -cmatch '\bh-(1\.5|2|2\.5)\s+w-(1\.5|2|2\.5)\b')
                $isSwitch = ($text -cmatch 'data-\[state=checked\]:(bg-primary|translate-x-)' -or $text -cmatch '\bh-6\s+w-11\b')
                if (-not ($isAmbient -or $isDot -or $isSwitch)) {
                    Add-Violation $rel $ln 'NO_ROUNDED_FULL' '非白名单元素禁止 rounded-full，请按 docs/design.md 使用 rounded-2xl/xl/lg/md'
                }
            }

            if ($text -cmatch 'rgba\(' -or $text -cmatch '\bbackdrop-blur-') {
                Add-Violation $rel $ln 'NO_RAW_GLASS_STYLE' '禁止硬编码 rgba() 或 backdrop-blur-*，请使用 glass.css 语义类'
            }

            if ($text -cmatch '\btransition-all\b') {
                Add-Violation $rel $ln 'NO_TRANSITION_ALL' '禁止使用 transition-all，请精确声明过渡属性（如 transition-colors）'
            }

            if (($rel -like 'web/src/views/*') -and ($text -cmatch '<(button|input)\b')) {
                Add-Violation $rel $ln 'NO_RAW_CONTROL_IN_VIEWS' '视图层禁止裸写 <button>/<input>，请复用 UI 原语或拆入 components/<domain>/'
            }
        }
    }
}

Write-Host "Checked $checked frontend files against docs/design.md rules."
if ($violations.Count -gt 0) {
    Write-Host "UI design rule violations found:" -ForegroundColor Red
    $violations | Format-Table -AutoSize
    exit 1
}

Write-Host "All frontend files passed UI design-system checks." -ForegroundColor Green
