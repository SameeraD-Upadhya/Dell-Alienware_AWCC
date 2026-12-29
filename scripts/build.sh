#!/usr/bin/env sh
set -eu
mkdir -p dist
SYSO="cmd/g15ctrl/rsrc_windows_amd64.syso"
trap 'rm -f "$SYSO"' EXIT
CGO_ENABLED=0 go run ./tools/genrsrc -manifest packaging/g15ctrl.manifest -out "$SYSO"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o dist/g15ctrl-windows-amd64.exe ./cmd/g15ctrl
rm -f "$SYSO"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o dist/g15ctrl-linux-amd64 ./cmd/g15ctrl
echo "Built dist/g15ctrl-windows-amd64.exe and dist/g15ctrl-linux-amd64"
