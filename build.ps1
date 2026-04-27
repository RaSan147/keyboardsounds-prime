# Build Keyboard Sounds Pro (frontend + Wails). Run from repo root.
# Usage: .\build.ps1
#        .\build.ps1 -clean -platform windows/amd64

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]] $WailsArgs
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$frontend = Join-Path $root "desktop\frontend"
$desktop = Join-Path $root "desktop"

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
