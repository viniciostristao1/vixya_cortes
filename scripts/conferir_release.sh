#!/bin/bash
# Confere o Release do Vixya Cortes: asset único com o nome fixo, link de download
# HTTP 200 e content-length igual ao asset; se a tag for a Latest, confere o link fixo.
# Uso: scripts/conferir_release.sh vX.Y.Z
set -euo pipefail
REPO="viniciostristao1/vixya_cortes"
ASSET="VixyaCortes-Windows.zip"
TAG="${1:-}"
if [ -z "$TAG" ]; then
  echo "uso: scripts/conferir_release.sh vX.Y.Z" >&2
  exit 1
fi

assets=$(gh release view "$TAG" --repo "$REPO" --json assets --jq '.assets[].name')
if [ "$assets" != "$ASSET" ]; then
  echo "ERRO: assets do release $TAG: [$(echo "$assets" | tr '\n' ' ')] (esperado só $ASSET)" >&2
  exit 1
fi
size=$(gh release view "$TAG" --repo "$REPO" --json assets --jq ".assets[] | select(.name==\"$ASSET\") | .size")

conferir_url() {
  local url="$1" code="000" len=""
  for _ in $(seq 1 12); do
    headers=$(curl -sSI -L "$url" 2>/dev/null || true)
    code=$(printf '%s\n' "$headers" | awk 'toupper($1) ~ /^HTTP/ {c=$2} END{print c}')
    len=$(printf '%s\n' "$headers" | tr -d '\r' | awk 'tolower($1)=="content-length:" {v=$2} END{print v}')
    [ "$code" = "200" ] && break
    sleep 5
  done
  if [ "$code" != "200" ]; then
    echo "ERRO: $url -> HTTP $code" >&2
    return 1
  fi
  if [ -n "$len" ] && [ "$len" != "$size" ]; then
    echo "ERRO: $url content-length=$len, asset size=$size" >&2
    return 1
  fi
  echo "ok: $url -> HTTP 200 ($size bytes, ~$((size / 1024 / 1024)) MiB)"
}

conferir_url "https://github.com/$REPO/releases/download/$TAG/$ASSET"
latest=$(gh release view --repo "$REPO" --json tagName --jq '.tagName')
if [ "$latest" = "$TAG" ]; then
  conferir_url "https://github.com/$REPO/releases/latest/download/$ASSET"
else
  echo "aviso: $TAG não é a Latest ($latest); não conferi o link latest" >&2
fi
echo "ok"
