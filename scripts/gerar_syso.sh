#!/bin/bash
# Gera rsrc_windows_amd64.syso (ícone + versão do .exe) a partir do appVersion do main.go.
# Requer go-winres no PATH: go install github.com/tc-hib/go-winres@latest
set -euo pipefail
cd "$(dirname "$0")/.."
VER=$(sed -n 's/^\s*appVersion\s*=\s*"\([^"]*\)".*/\1/p' main.go | head -n 1)
if [ -z "$VER" ]; then
  echo "ERRO: não achei appVersion em main.go" >&2
  exit 1
fi
if ! command -v go-winres >/dev/null 2>&1; then
  echo "ERRO: go-winres não encontrado no PATH (go install github.com/tc-hib/go-winres@latest)" >&2
  exit 1
fi
go-winres simply --arch amd64 --out rsrc \
  --product-version "$VER" --file-version "$VER" \
  --file-description "Vixya Cortes" --product-name "Vixya Cortes" \
  --copyright "VinyApps" --original-filename "VixyaCortes.exe" \
  --icon assets/icon.ico --manifest cli
echo "ok: rsrc_windows_amd64.syso (versão $VER)"
