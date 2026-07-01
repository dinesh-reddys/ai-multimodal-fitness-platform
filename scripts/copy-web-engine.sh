#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENGINE="$ROOT/packages/webgl-exercise-engine"
MOBILE_WEB="$ROOT/apps/mobile/web"

cd "$ENGINE"
npm install
npm run build
test -f "$MOBILE_WEB/fitai_engine.js"
