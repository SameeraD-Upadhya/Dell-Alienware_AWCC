#!/usr/bin/env sh
set -eu
mkdir -p dist
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o dist/g15ctrl-windows-amd64.exe ./cmd/g15ctrl
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o dist/g15ctrl-linux-amd64 ./cmd/g15ctrl
echo "Built dist/g15ctrl-windows-amd64.exe and dist/g15ctrl-linux-amd64"
