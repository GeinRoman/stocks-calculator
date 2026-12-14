#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
command -v go >/dev/null
command -v npm >/dev/null
command -v pkg-config >/dev/null
if ! pkg-config --exists gtk+-3.0 webkit2gtk-4.1; then
    printf '%s\n' 'GTK 3 and WebKitGTK 4.1 development packages are required.' >&2
    exit 1
fi

cd "$ROOT/frontend"
npm ci
VITE_DESKTOP=1 npm run build

cd "$ROOT"
mkdir -p dist/desktop/linux
CGO_ENABLED=1 go build -trimpath -tags 'desktop,production,webkit2_41' -o dist/desktop/linux/stocks-calculator ./cmd/desktop
printf '%s\n' "Built $ROOT/dist/desktop/linux/stocks-calculator"
