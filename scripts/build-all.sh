#!/usr/bin/env sh
# Build Orbit for all supported desktop platforms into dist/.
#
# Usage:
#   scripts/build-all.sh                    # version from git describe
#   VERSION=1.2.3 scripts/build-all.sh      # explicit version
#   SKIP_PACKAGES=1 scripts/build-all.sh    # raw binaries only
#   TARGETS=windows:amd64,linux:amd64 scripts/build-all.sh
#
# Outputs:
#   dist/orbit-<ver>-<os>-<arch>[.exe]   raw binary
#   dist/orbit-<ver>-<os>-<arch>.zip     Windows archive (binary + README + docs/CONFIGURATION.md)
#   dist/orbit-<ver>-<os>-<arch>.tar.gz  Unix archive (binary + README + docs/CONFIGURATION.md)
#   dist/checksums.txt                   SHA256 sums for the archives produced here
#
# Safe to re-run: only same-named outputs are overwritten, other files under
# dist/ are left alone.
set -eu
cd "$(dirname "$0")/.."

if [ -z "${VERSION:-}" ]; then
  VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
fi
OUT="dist"
TARGETS="${TARGETS:-windows:amd64 linux:amd64 linux:arm64 darwin:amd64 darwin:arm64}"
SKIP_PACKAGES="${SKIP_PACKAGES:-0}"
mkdir -p "$OUT"

echo "version: $VERSION"
LDFLAGS="-s -w -X orbit/internal/orbit.Version=${VERSION}"

# Rebuild the Windows resource file from orbit.rc when windres is available.
# Without windres (e.g. on Linux/macOS) the committed orbit_windows_amd64.syso
# is used; Go only links it for windows/amd64 targets.
if command -v windres >/dev/null 2>&1 && [ -f orbit.rc ]; then
  echo "rebuilding orbit_windows_amd64.syso with windres"
  if windres -i orbit.rc -o orbit_windows_amd64.syso -O coff --include-dir .; then
    echo "note: orbit_windows_amd64.syso was regenerated; commit it if the icon changed"
  else
    echo "warning: windres failed; using the committed orbit_windows_amd64.syso" >&2
  fi
fi

STAGE_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/orbit-pkg.XXXXXX")"
trap 'rm -rf "$STAGE_ROOT"' EXIT INT TERM
ARCHIVES=""

build() {
  goos="$1"; goarch="$2"
  ext=""
  if [ "$goos" = "windows" ]; then ext=".exe"; fi
  base="orbit-${VERSION}-${goos}-${goarch}"
  exe="$OUT/${base}${ext}"
  echo "building $exe"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags "$LDFLAGS" -o "$exe" .

  if [ "$SKIP_PACKAGES" = "1" ]; then return 0; fi

  stage="$STAGE_ROOT/$base"
  mkdir -p "$stage/docs"
  cp "$exe" "$stage/orbit${ext}"
  cp README.md "$stage/README.md"
  cp docs/CONFIGURATION.md "$stage/docs/CONFIGURATION.md"
  if [ "$goos" = "windows" ]; then
    archive="$OUT/${base}.zip"
    echo "packaging $archive"
    rm -f "$archive"
    if command -v zip >/dev/null 2>&1; then
      (cd "$STAGE_ROOT" && zip -qr "$OLDPWD/$archive" "$base")
    else
      # bsdtar (macOS/Windows), busybox tar -z or GNU tar can all do zip with -a.
      tar -a -cf "$archive" -C "$STAGE_ROOT" "$base"
    fi
  else
    archive="$OUT/${base}.tar.gz"
    echo "packaging $archive"
    rm -f "$archive"
    tar -czf "$archive" -C "$STAGE_ROOT" "$base"
  fi
  ARCHIVES="$ARCHIVES $archive"
}

for t in $TARGETS; do
  goos="${t%%:*}"
  goarch="${t#*:}"
  if [ "$goos" = "windows" ] && [ "$goarch" != "amd64" ]; then
    echo "warning: skipping $t: only windows/amd64 has an embedded resource (.syso)" >&2
    continue
  fi
  build "$goos" "$goarch"
done

if [ "$SKIP_PACKAGES" != "1" ] && [ -n "$ARCHIVES" ]; then
  # Merge with any checksums.txt already in dist/ so repeated runs for a
  # subset of targets keep entries for archives built earlier.
  sumfile="$OUT/checksums.txt"
  tmp="$STAGE_ROOT/checksums.txt"
  if [ -f "$sumfile" ]; then cp "$sumfile" "$tmp"; fi
  for a in $ARCHIVES; do
    base="$(basename "$a")"
    if [ -f "$tmp" ]; then
      grep -v "  ${base}\$" "$tmp" > "$tmp.new" || true
      mv "$tmp.new" "$tmp"
    fi
    if command -v sha256sum >/dev/null 2>&1; then
      (cd "$(dirname "$a")" && sha256sum "$base") >> "$tmp"
    else
      (cd "$(dirname "$a")" && shasum -a 256 "$base") >> "$tmp"
    fi
  done
  LC_ALL=C sort -k2 "$tmp" > "$sumfile"
  echo "checksums: $sumfile"
fi

echo "done: $OUT"
