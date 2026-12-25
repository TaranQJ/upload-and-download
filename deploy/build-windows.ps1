# Build the Windows release of the customized FileBrowser Quantum (zh-cn edition).
# Usage:
#   powershell -ExecutionPolicy Bypass -File deploy\build-windows.ps1
#   powershell -ExecutionPolicy Bypass -File deploy\build-windows.ps1 -Version v2.1.6-zh
param(
    [string]$Version = "v2.1.6-zh",
    [string]$OutputDir = "",
    [string]$GoBin = ""
)

$ErrorActionPreference = "Stop"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$Frontend = Join-Path $Root "frontend"
$Backend = Join-Path $Root "backend"
$Embed = Join-Path $Backend "internal\web\embed"
$WebDist = Join-Path $Backend "internal\web\dist"
if ([string]::IsNullOrWhiteSpace($OutputDir)) {
    $OutputDir = Join-Path $Root "dist"
}

if ([string]::IsNullOrWhiteSpace($GoBin)) {
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) {
        $GoBin = $cmd.Source
    } else {
        $fallback = Join-Path $Root "..\runtime\go-toolchain\go\bin\go.exe"
        if (Test-Path $fallback) {
            $GoBin = (Resolve-Path $fallback).Path
        } else {
            throw "go.exe not found. Install Go 1.27+ or pass -GoBin <path>."
        }
    }
}
$NodeCmd = Get-Command node -ErrorAction SilentlyContinue
if (-not $NodeCmd) { throw "node is required (Node.js 22+)." }

Write-Host "[1/4] Building frontend..." -ForegroundColor Cyan
Push-Location $Frontend
try {
    if (-not (Test-Path (Join-Path $Frontend "node_modules"))) {
        npm ci
    }
    npx vite build
    if ($LASTEXITCODE -ne 0) { throw "vite build failed" }
} finally {
    Pop-Location
}

Write-Host "[2/4] Syncing embedded assets..." -ForegroundColor Cyan
if (-not (Test-Path $WebDist)) { throw "frontend dist folder not found: $WebDist" }
if (Test-Path $Embed) {
    Get-ChildItem -Path $Embed -Force |
        Where-Object { $_.Name -ne ".gitignore" } |
        Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
} else {
    New-Item -ItemType Directory -Path $Embed | Out-Null
}
Copy-Item -Path (Join-Path $WebDist "*") -Destination $Embed -Recurse -Force

Write-Host "[3/4] Building backend executable..." -ForegroundColor Cyan
New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
$Sha = "unknown"
try {
    $Sha = (& git -C $Root rev-parse --short HEAD 2>$null)
    if ([string]::IsNullOrWhiteSpace($Sha)) { $Sha = "unknown" } else { $Sha = $Sha.Trim() }
} catch { $Sha = "unknown" }
$ExePath = Join-Path $OutputDir "filebrowser-zh.exe"
$LdFlags = "-s -w -X github.com/gtsteffaniak/filebrowser/backend/internal/version.Version=$Version -X github.com/gtsteffaniak/filebrowser/backend/internal/version.CommitSHA=$Sha"
$env:CGO_ENABLED = "0"
Push-Location $Backend
try {
    & $GoBin build -trimpath "-ldflags=$LdFlags" -o $ExePath .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally {
    Pop-Location
}

Write-Host "[4/4] Assembling release package..." -ForegroundColor Cyan
Copy-Item (Join-Path $Root "LICENSE") $OutputDir -Force
Copy-Item (Join-Path $Root "THIRD_PARTY_NOTICES.md") $OutputDir -Force
Copy-Item (Join-Path $Root "deploy\config.example.yaml") (Join-Path $OutputDir "config.example.yaml") -Force
Copy-Item (Join-Path $Root "deploy\nginx.conf.example") (Join-Path $OutputDir "nginx.conf.example") -Force
Copy-Item (Join-Path $Root "deploy\README.md") (Join-Path $OutputDir "DEPLOYMENT.md") -Force

Write-Host ""
Write-Host "Release built: $OutputDir" -ForegroundColor Green
Write-Host "  executable : $ExePath"
Write-Host "  version    : $Version ($Sha)"
