# Shared Go/Wails build environment for reproducible, AV-friendlier release binaries.
# Dot-source from other scripts: . "$PSScriptRoot\build-env.ps1"

$ErrorActionPreference = "Stop"

# Required for miniaudio (malgo).
$env:CGO_ENABLED = "1"

# Strip local paths from binaries; omit VCS stamps (smaller, fewer heuristic triggers).
$goFlags = @("-trimpath", "-buildvcs=false")
if ($env:GOFLAGS) {
    $goFlags += $env:GOFLAGS.Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)
}
$env:GOFLAGS = ($goFlags | Select-Object -Unique) -join " "

# Build cache under the repo (optional; avoids %TEMP%\go-build paths some AVs quarantine aggressively).
$repoRoot = if ($PSScriptRoot) { Split-Path -Parent $PSScriptRoot } else { Get-Location }
$localCache = Join-Path $repoRoot ".gocache"
if (-not (Test-Path $localCache)) {
    New-Item -ItemType Directory -Path $localCache -Force | Out-Null
}
$env:GOCACHE = $localCache

# Linker flags: strip debug tables/symbols for release-sized binaries.
$script:WailsLdFlags = "-s -w"
