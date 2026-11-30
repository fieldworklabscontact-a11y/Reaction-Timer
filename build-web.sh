#!/bin/bash
set -e

rm -rf dist
mkdir -p dist

cp web/index.html dist/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/

GOOS=js GOARCH=wasm go build -o dist/game.wasm .
