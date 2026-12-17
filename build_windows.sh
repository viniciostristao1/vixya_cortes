#!/bin/bash
# Gera dist/VixyaCortes.exe para Windows. Requer Go 1.23+.
# O caminho oficial de release é o workflow .github/workflows/build-windows.yml.
set -euo pipefail
cd "$(dirname "$0")"
if command -v go-winres >/dev/null 2>&1; then
  scripts/gerar_syso.sh
else
  echo "aviso: go-winres ausente; usando rsrc_windows_amd64.syso do repositório (pode estar com versão anterior)" >&2
fi
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/VixyaCortes.exe .
echo "OK: dist/VixyaCortes.exe"
echo "Pacote: junte VixyaCortes.exe, VixyaCortes-minimizado.bat, LEIA-ME.txt, yt-dlp.exe, deno.exe, ffmpeg.exe e ffprobe.exe."
