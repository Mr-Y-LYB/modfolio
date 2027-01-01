#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
GO=${GO:-go}
OUT=${1:-out}
mkdir -p "$OUT"
GOFLAGS=-buildvcs=false "$GO" test -count=1 ./...
GOFLAGS=-buildvcs=false "$GO" vet ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO" build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o "$OUT/Modfolio.exe" .
