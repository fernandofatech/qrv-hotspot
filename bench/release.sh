#!/bin/bash
# Builds the release tarball: ce-pid (armv7), the pinned upstream programs built on the bench, their
# read-only data, the modem firmware images and the installer. Writes dist/qrv-<version>-armhf.tar.gz
# and a SOURCES.txt with the exact upstream commit of every binary (GPL-2.0 source offer).
# usage: bench/release.sh <bench user@host> [version]
set -euo pipefail
BENCH=${1:?bench user@host}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
VER=${2:-$(git -C "$ROOT" describe --tags --always --dirty)}
NAME="qrv-$VER-armhf"
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
OUT="$STAGE/$NAME"
mkdir -p "$OUT/bin" "$ROOT/dist"

echo "== ce-pid $VER (armv7)"
(cd "$ROOT/daemon" && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.version=$VER" -o "$OUT/bin/ce-pid" ./cmd/ce-pid)

echo "== upstream programs from $BENCH"
scp -q -r "$BENCH:/opt/ce-bench/bin/." "$OUT/bin/"
scp -q -r "$BENCH:/opt/ce-bench/share" "$OUT/share"
mkdir -p "$OUT/share/dmr-audio" && cp "$ROOT"/share/dmr-audio/*.ambe "$ROOT"/share/dmr-audio/*.indx "$OUT/share/dmr-audio/"
ssh "$BENCH" 'cd ~/ce-bench-src && for d in */; do d=${d%/}; [ -e "$d/.git" ] || continue;
  printf "%-18s %s %s\n" "$d" "$(git -C "$d" config --get remote.origin.url 2>/dev/null || echo worktree)" "$(git -C "$d" rev-parse HEAD)"; done' \
  > "$OUT/SOURCES.txt"
cat >> "$OUT/SOURCES.txt" <<'EOF'

The programs in bin/ other than ce-pid are built, unmodified, from the repositories and commits
above (GPL-2.0). MMDVM-Host-M17 is g4klx/MMDVM-Host at the commit of its worktree. The modem images
in share/firmware come from juribeparada/MMDVM_HS (GPL-2.0). The source of ce-pid is
https://github.com/fernandofatech/qrv-hotspot at the tag of this release.
EOF

cp -r "$ROOT/image" "$OUT/image"
cp "$ROOT/LICENSE" "$ROOT/README.md" "$OUT/" 2>/dev/null || true
echo "$VER" > "$OUT/VERSION"
COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -C "$STAGE" -czf "$ROOT/dist/$NAME.tar.gz" "$NAME"
(cd "$ROOT/dist" && shasum -a 256 "$NAME.tar.gz" > "$NAME.tar.gz.sha256")
cp "$ROOT/image/install-qrv.sh" "$ROOT/dist/install-qrv.sh"
ls -la "$ROOT/dist"
