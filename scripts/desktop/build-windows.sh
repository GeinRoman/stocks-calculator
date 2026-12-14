#!/bin/sh
set -eu

# Cross-compile the Windows amd64 executable from a Unix-like build host.
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
command -v go >/dev/null
command -v npm >/dev/null

cd "$ROOT/frontend"
npm ci
VITE_DESKTOP=1 npm run build

cd "$ROOT"
mkdir -p dist/desktop/windows
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -tags 'desktop,production' -o dist/desktop/windows/stocks-calculator.exe ./cmd/desktop
printf '%s\n' "Built $ROOT/dist/desktop/windows/stocks-calculator.exe"
