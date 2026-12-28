#!/bin/sh
# Compiles the engine to web/zany.wasm. Needs only Go.
set -e
cd "$(dirname "$0")"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/zany.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js
ls -lh web/zany.wasm | awk '{print "web/zany.wasm", $5}'
