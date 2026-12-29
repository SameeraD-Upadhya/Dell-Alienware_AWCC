#!/usr/bin/env sh
set -eu
VERSION="${1:-dev}"
STAGE="dist/pkg-linux/g15ctrl-${VERSION}-linux-amd64"
TAR="dist/g15ctrl-${VERSION}-linux-amd64.tar.gz"

rm -rf "dist/pkg-linux" "$TAR"
mkdir -p "$STAGE"
trap 'rm -rf dist/pkg-linux' EXIT

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "$STAGE/g15ctrl" ./cmd/g15ctrl
cp packaging/g15ctrl.service "$STAGE/"
cp packaging/g15ctrl-sleep.sh "$STAGE/"
cp packaging/install-linux.sh "$STAGE/"
cp packaging/uninstall-linux.sh "$STAGE/"
chmod 0755 "$STAGE/g15ctrl" "$STAGE/g15ctrl-sleep.sh" "$STAGE/install-linux.sh" "$STAGE/uninstall-linux.sh"
cp LICENSE "$STAGE/"
if [ -f README.md ]; then
  cp README.md "$STAGE/"
fi

tar -C dist/pkg-linux -czf "$TAR" "g15ctrl-${VERSION}-linux-amd64"
echo "Packaged $TAR"
