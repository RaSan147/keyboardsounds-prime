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
exec wails build "$@"
