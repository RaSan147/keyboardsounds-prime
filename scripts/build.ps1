# Build Keyboard Sounds Prime (frontend + Wails). Run from repo root via .\scripts\build.ps1 or .\build.ps1 wrapper.
# Usage: .\scripts\build.ps1
#        .\scripts\build.ps1 -clean -platform windows/amd64

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]] $WailsArgs
)

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$frontend = Join-Path $repoRoot "desktop\frontend"
$desktop = Join-Path $repoRoot "desktop"

Write-Host "==> frontend: npm + vite build"
Push-Location $frontend
try {
    if (Test-Path "package-lock.json") {
        npm ci
    } else {
        npm install
    }
    npm run build
} finally {
    Pop-Location
}

Write-Host "==> desktop: wails build"
Push-Location $desktop
try {
    if ($WailsArgs.Count -gt 0) {
        & wails build @WailsArgs
    } else {
        & wails build
    }
} finally {
    Pop-Location
}

Write-Host "Done."
