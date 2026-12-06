# Build Keyboard Sounds Prime (frontend + Wails). Run from repo root via .\scripts\build.ps1 or .\build.ps1 wrapper.
# Usage: .\scripts\build.ps1
#        .\scripts\build.ps1 -clean -platform windows/amd64

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]] $WailsArgs
)

$ErrorActionPreference = "Stop"

. "$PSScriptRoot\build-env.ps1"

$repoRoot = Split-Path -Parent $PSScriptRoot
$frontend = Join-Path $repoRoot "desktop\frontend"
$desktop = Join-Path $repoRoot "desktop"

Write-Host "==> build env: CGO_ENABLED=$env:CGO_ENABLED GOFLAGS=$env:GOFLAGS GOCACHE=$env:GOCACHE"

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

Write-Host "==> desktop: wails build (ldflags: $script:WailsLdFlags)"
Push-Location $desktop
try {
    $wailsBuildArgs = @("-ldflags", $script:WailsLdFlags) + $WailsArgs
    & wails build @wailsBuildArgs
} finally {
    Pop-Location
}

# Ensure bundled-profiles are placed next to the executable in desktop/build/bin for standalone/local runs
$binDir = Join-Path $desktop "build\bin"
if (Test-Path $binDir) {
    Write-Host "==> copying bundled-profiles to build output directory"
    Copy-Item -Path (Join-Path $desktop "bundled-profiles") -Destination (Join-Path $binDir "bundled-profiles") -Recurse -Force
}

Write-Host "Done."
