#!/usr/bin/env bash
# Build Keyboard Sounds Prime (frontend + Wails). Run from repo root via ./scripts/build.sh or ./build.sh wrapper.
# Usage: ./scripts/build.sh
#        ./scripts/build.sh -clean -platform linux/amd64

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT/desktop/frontend"
if [[ -f package-lock.json ]]; then
  npm ci
else
  npm install
fi
npm run build

cd "$ROOT/desktop"
wails build "$@"

# Ensure bundled-profiles are placed next to the executable in desktop/build/bin for standalone/local runs
if [[ -d "$ROOT/desktop/build/bin" ]]; then
  echo "==> copying bundled-profiles to build output directory"
  cp -r "$ROOT/desktop/bundled-profiles" "$ROOT/desktop/build/bin/"
fi
