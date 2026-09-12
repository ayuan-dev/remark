<#
.SYNOPSIS
    Universal Go cross-platform build script (for Windows dev environment)
.DESCRIPTION
    Reads module name from go.mod as output filename. By default builds ONLY
    the current platform (this project is Windows-only). Pass -Targets to also
    build other platforms. Drop this script into any Go project root and run
    it, no edits needed.
.PARAMETER Targets
    Comma-separated targets "os/arch", e.g. -Targets "linux/amd64,darwin/arm64"
.PARAMETER Current
    Also build current dev platform (default $true)
.PARAMETER Version
    Version tag appended to filename, e.g. remark-v1.2.0-linux-amd64
.PARAMETER OutDir
    Output directory (default build)
.EXAMPLE
    .\build.ps1                         # current + default targets
    .\build.ps1 -Targets "linux/amd64"  # only linux/amd64
    .\build.ps1 -Version "1.0.0"        # with version suffix
    .\build.ps1 -Current:$false         # default targets only
#>

param(
    [string]$Targets = "",
    [bool]$Current = $true,
    [string]$Version = "",
    [string]$OutDir = "build"
)

$ErrorActionPreference = "Stop"

# Read module name from go.mod
if (-not (Test-Path "go.mod")) {
    Write-Error "go.mod not found. Run this script in a Go project root."
    exit 1
}
# Use Select-String to avoid Get-Content encoding mis-detection on some go.mod files
$match = Select-String -Path "go.mod" -Pattern '^\s*module\s+(\S+)'
if ($null -eq $match) {
    $moduleName = "app"
} else {
    $moduleName = $match.Matches[0].Groups[1].Value -replace '.*/', ''
}
if ([string]::IsNullOrWhiteSpace($moduleName)) { $moduleName = "app" }

# Default: build only the current platform (this project is Windows-only).
# Pass -Targets to build other platforms, e.g. -Targets "linux/amd64,darwin/arm64"
$defaultTargets = @()

# Build target list
$targetList = @()
$currentOS = $(go env GOOS)
$currentArch = $(go env GOARCH)
$currentTarget = "$currentOS/$currentArch"

if ($Current) { $targetList += $currentTarget }
if ($Targets -ne "") {
    $targetList += $Targets -split ',' | ForEach-Object { $_.Trim() }
} else {
    $targetList += $defaultTargets
}
$targetList = $targetList | Select-Object -Unique

if ($targetList.Count -eq 0) {
    Write-Error "No build target. Current platform is disabled and no -Targets given."
    exit 1
}

# Version suffix
$verSuffix = ""
if ($Version -ne "") { $verSuffix = "-v$Version" }

# Separate current platform from others
$pureTargets = $targetList | Where-Object { $_ -ne $currentTarget }
$hasCurrent = $targetList -contains $currentTarget

# Ensure output dir
if (-not (Test-Path $OutDir)) { New-Item -ItemType Directory -Path $OutDir | Out-Null }

Write-Host "Module : $moduleName" -ForegroundColor Cyan
Write-Host "OutDir : $OutDir" -ForegroundColor Cyan
Write-Host "Current: $currentTarget" -ForegroundColor Cyan
Write-Host "Targets:" -ForegroundColor Cyan
$targetList | ForEach-Object { Write-Host "  - $_" -ForegroundColor Gray }

$ok = @()
$fail = @()

# 图标资源生成：若存在 winres/winres.json，用 go-winres 生成 .syso 供 go build 嵌入 exe 图标
function Ensure-WinRes {
    if (-not (Test-Path "winres/winres.json")) { return }
    if ($null -eq (Get-Command go-winres -ErrorAction SilentlyContinue)) {
        Write-Host "go-winres not found, installing..." -ForegroundColor Yellow
        go install github.com/tc-hib/go-winres@latest
        if ($LASTEXITCODE -ne 0) { throw "go-winres install failed" }
    }
    Write-Host "Generating Windows icon resources..." -ForegroundColor Yellow
    go-winres make
    if ($LASTEXITCODE -ne 0) { throw "go-winres make failed" }
}

function Build-One($os, $arch, $outName) {
    $env:GOOS = $os
    $env:GOARCH = $arch
    $ext = if ($os -eq "windows") { ".exe" } else { "" }
    $outPath = Join-Path $OutDir "$outName$ext"
    Write-Host "`n==> Build $os/$arch -> $outPath" -ForegroundColor Yellow
    try {
        go build -trimpath -o $outPath .
        if ($LASTEXITCODE -ne 0) { throw "go build returned $LASTEXITCODE" }
        $ok += "$os/$arch"
        Write-Host "    OK" -ForegroundColor Green
    } catch {
        $fail += "$os/$arch"
        Write-Host "    FAILED: $_" -ForegroundColor Red
    }
}

# Current platform: output without -os-arch suffix for easy local run
Ensure-WinRes
if ($hasCurrent) {
    $os, $arch = $currentTarget -split '/'
    Build-One $os $arch "$moduleName$verSuffix"
}

# Other platforms: with -os-arch suffix
foreach ($t in $pureTargets) {
    $os, $arch = $t -split '/'
    Build-One $os $arch "$moduleName$verSuffix-$os-$arch"
}

# Restore env
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "`n========== Build Summary ==========" -ForegroundColor Cyan
Write-Host "Success ($($ok.Count)): $($ok -join ', ')" -ForegroundColor Green
if ($fail.Count -gt 0) {
    Write-Host "Failed ($($fail.Count)): $($fail -join ', ')" -ForegroundColor Red
    exit 1
}
Write-Host "All done. Output: $OutDir" -ForegroundColor Green
