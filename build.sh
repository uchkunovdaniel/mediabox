#!/bin/bash
# Builds the ready-to-copy folder: dist/MediaBox
set -euo pipefail
cd "$(dirname "$0")"
out=dist/MediaBox
rm -rf "$out"; mkdir -p "$out"/{linux,windows}
cp linux/* "$out/linux/"; cp ui/icon.svg "$out/linux/mediabox.svg"; cp windows/* "$out/windows/"
cp README.md BUILDING.md LICENSE preview.png themes.png "$out/"
cp ui/fonts/LICENSES.txt "$out/FONT-LICENSES.txt"
cp LICENSE ui/fonts/LICENSES.txt "$out/linux/"
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags '-s -w' -o "$out/linux/mediabox" . & a=$!
GOOS=windows go build -trimpath -ldflags '-s -w -H windowsgui' -o "$out/windows/MediaBox.exe" . & b=$!
wait "$a"; wait "$b"
# What linux/mediabox-setup downloads: the linux folder alone, which is half the size.
cp linux/mediabox-setup dist/
COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -czf dist/MediaBox-linux.tar.gz -C "$out" -s '/^linux/MediaBox/' linux 2>/dev/null ||
  tar -czf dist/MediaBox-linux.tar.gz -C "$out" --transform 's/^linux/MediaBox/' linux
ls -lh "$out"/linux/mediabox "$out"/windows/MediaBox.exe
