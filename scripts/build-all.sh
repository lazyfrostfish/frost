#!/usr/bin/env sh
# Build Orbit for all supported desktop platforms into dist/.
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-1.0.0}"
OUT="dist"
mkdir -p "$OUT"
LDFLAGS="-s -w -X orbit/internal/orbit.Version=${VERSION}"

build() {
  goos="$1"; goarch="$2"; ext="$3"
  out="$OUT/orbit-${VERSION}-${goos}-${goarch}${ext}"
  echo "building $out"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags "$LDFLAGS" -o "$out" .
}

build windows amd64 .exe
build linux   amd64 ""
build linux   arm64 ""
build darwin  amd64 ""
build darwin  arm64 ""
echo "done: $OUT"
