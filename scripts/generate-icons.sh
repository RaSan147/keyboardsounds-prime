#!/usr/bin/env bash
# Generate icons from images/app-icon.png (requires ImageMagick `magick` on PATH).
# Usage: ./scripts/generate-icons.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SRC="$REPO_ROOT/images/app-icon.png"

if [[ ! -f "$SRC" ]]; then
  echo "Missing source icon: $SRC" >&2
  exit 1
fi
if ! command -v magick &>/dev/null; then
  echo "ImageMagick 'magick' not found on PATH." >&2
  exit 1
fi

SQ="$(mktemp "${TMPDIR:-/tmp}/kbs-appicon-sq-XXXXXX.png")"
cleanup() { rm -f "$SQ"; }
trap cleanup EXIT

read -r W H < <(magick identify -format "%w %h" "$SRC")
SIDE="$W"
if (( H < W )); then SIDE="$H"; fi

magick "$SRC" -gravity Center -crop "${SIDE}x${SIDE}+0+0" +repage PNG32:"$SQ"

OUT_APPICON="$REPO_ROOT/desktop/build/appicon.png"
mkdir -p "$(dirname "$OUT_APPICON")"
magick "$SQ" -resize 1024x1024 PNG32:"$OUT_APPICON"

OUT_ICO="$REPO_ROOT/desktop/build/windows/icon.ico"
mkdir -p "$(dirname "$OUT_ICO")"
magick "$OUT_APPICON" -define icon:auto-resize=256,128,96,64,48,32,16 "$OUT_ICO"

OUT_FE="$REPO_ROOT/desktop/frontend/src/assets/images/app-icon.png"
mkdir -p "$(dirname "$OUT_FE")"
magick "$SQ" -resize 512x512 PNG32:"$OUT_FE"

echo "OK: $OUT_APPICON"
echo "OK: $OUT_ICO"
echo "OK: $OUT_FE"
