#!/bin/sh
# Cross-compila o instalador no Linux. O manifesto pede asInvoker: o nome
# "Instalador" faria o Windows pedir UAC na abertura, e o manifesto desliga isso.
set -eu
cd "$(dirname "$0")"
mkdir -p dist
go run github.com/tc-hib/go-winres@v0.3.3 make \
  --in winres/winres.json \
  --arch amd64 \
  --out cmd/yami-os-instalador/rsrc
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -trimpath \
  -ldflags "-s -w -buildid= -H windowsgui" \
  -o dist/YamiOS-Instalador.exe \
  ./cmd/yami-os-instalador
if ! strings -a dist/YamiOS-Instalador.exe | grep -q 'level="asInvoker"'; then
  echo "o .exe não contém requestedExecutionLevel asInvoker" >&2
  exit 1
fi
echo "dist/YamiOS-Instalador.exe"
