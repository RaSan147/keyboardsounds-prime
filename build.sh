#!/usr/bin/env bash
# Build Keyboard Sounds Pro (frontend + Wails). Run from repo root.
# Usage: ./build.sh
#        ./build.sh -clean -platform linux/amd64

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT/desktop/frontend"
if [[ -f package-lock.json ]]; then
  npm ci
else
  npm install
fi
npm run build

cd "$ROOT/desktop"
exec wails build "$@"
