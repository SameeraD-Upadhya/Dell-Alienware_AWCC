#!/usr/bin/env sh
set -eu
VERSION="${1:-dev}"
STAGE="dist/pkg-win"
ZIP="dist/g15ctrl-${VERSION}-windows-amd64.zip"
SYSO="cmd/g15ctrl/rsrc_windows_amd64.syso"

rm -rf "$STAGE" "$ZIP"
mkdir -p "$STAGE"
trap 'rm -f "$SYSO"; rm -rf "$STAGE"' EXIT

CGO_ENABLED=0 go run ./tools/genrsrc -manifest packaging/g15ctrl.manifest -out "$SYSO"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "$STAGE/g15ctrl.exe" ./cmd/g15ctrl
rm -f "$SYSO"

cp LICENSE "$STAGE/LICENSE"
if [ -f README.md ]; then
  cp README.md "$STAGE/README.md"
fi

(cd "$STAGE" && zip -r "../../$ZIP" .)
echo "Packaged $ZIP"
