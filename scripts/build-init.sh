#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
OUT="$ROOT/dist"
mkdir -p "$OUT"

cd "$ROOT"

for arch in amd64 arm64; do
  echo "Building fortis-init for FreeBSD/$arch"
  CGO_ENABLED=0 GOOS=freebsd GOARCH="$arch" \
    go build -trimpath -ldflags="-s -w" \
    -o "$OUT/fortis-init-freebsd-$arch" ./cmd/fortis-init
done

echo "Builds written to $OUT"
