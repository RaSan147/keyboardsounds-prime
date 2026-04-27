# Generate Windows/Linux/macOS-related icons from images/app-icon.png (requires ImageMagick `magick` on PATH).
# Usage: .\scripts\generate-icons.ps1

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$src = Join-Path $repoRoot "images\app-icon.png"

if (-not (Test-Path $src)) {
    Write-Error "Missing source icon: $src"
    exit 1
}

$magick = Get-Command magick -ErrorAction SilentlyContinue
if (-not $magick) {
    Write-Error "ImageMagick not found (expected 'magick' on PATH)."
    exit 1
}

$sq = Join-Path ([System.IO.Path]::GetTempPath()) ("kbs-appicon-sq-" + [Guid]::NewGuid().ToString() + ".png")
try {
    $dims = (& magick identify -format "%w %h" $src).Trim() -split '\s+'
    $w = [int]$dims[0]
    $h = [int]$dims[1]
    $side = [Math]::Min($w, $h)

    & magick $src -gravity Center -crop "${side}x${side}+0+0" +repage PNG32:$sq

    $buildAppicon = Join-Path $repoRoot "desktop\build\appicon.png"
    & magick $sq -resize 1024x1024 PNG32:$buildAppicon

    $ico = Join-Path $repoRoot "desktop\build\windows\icon.ico"
    New-Item -ItemType Directory -Force -Path (Split-Path $ico) | Out-Null
    & magick $buildAppicon -define icon:auto-resize=256,128,96,64,48,32,16 $ico

    $fe = Join-Path $repoRoot "desktop\frontend\src\assets\images\app-icon.png"
    New-Item -ItemType Directory -Force -Path (Split-Path $fe) | Out-Null
    & magick $sq -resize 512x512 PNG32:$fe

    Write-Host "OK: $buildAppicon"
    Write-Host "OK: $ico"
    Write-Host "OK: $fe"
} finally {
    Remove-Item -LiteralPath $sq -ErrorAction SilentlyContinue
}
