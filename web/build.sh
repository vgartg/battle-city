#!/bin/sh
# Builds the browser version into dist/web
set -e
cd "$(dirname "$0")/.."
out=dist/web
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "$out/game.wasm" ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/screenshots/title.png web/icon.png "$out/"
sed "s/SIZE/$(wc -c < "$out/game.wasm" | tr -d ' ')/" web/index.html > "$out/index.html"
