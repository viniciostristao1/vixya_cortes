#!/bin/bash
# Gera VixyaCortes.exe para Windows. Requer Go 1.23+.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/VixyaCortes.exe .
echo "OK: dist/VixyaCortes.exe"
echo "Depois coloque yt-dlp.exe, ffmpeg.exe e ffprobe.exe em dist/ e compacte."
