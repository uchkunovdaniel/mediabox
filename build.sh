#!/bin/bash
# Builds the ready-to-copy folder: dist/MediaBox
set -euo pipefail
cd "$(dirname "$0")"
out=dist/MediaBox
rm -rf "$out"; mkdir -p "$out"/{linux,windows}
cp linux/* "$out/linux/"; cp ui/icon.svg "$out/linux/mediabox.svg"; cp windows/* "$out/windows/"
cp README.md BUILDING.md LICENSE preview.png themes.png "$out/"
cp ui/fonts/LICENSES.txt "$out/FONT-LICENSES.txt"
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags '-s -w' -o "$out/linux/mediabox" . & a=$!
GOOS=windows go build -trimpath -ldflags '-s -w -H windowsgui' -o "$out/windows/MediaBox.exe" . & b=$!
wait "$a"; wait "$b"
ls -lh "$out"/linux/mediabox "$out"/windows/MediaBox.exe
