#!/bin/bash
# Copies the gateway binaries built on the bench and the current ce-pid to a hotspot, installs them
# and restarts QRV. Same armhf userland on both ends (Raspberry Pi OS 32-bit).
# usage: bench/deploy.sh <bench user@host> <hotspot user@host>
set -euo pipefail
BENCH=${1:?bench user@host}
TARGET=${2:?hotspot user@host}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT

echo "== build ce-pid (armv7)"
(cd "$ROOT/daemon" && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.version=$(git -C "$ROOT" describe --always --dirty)" -o "$STAGE/bin/ce-pid" ./cmd/ce-pid)

echo "== fetch gateways from $BENCH"
scp -q -r "$BENCH:/opt/ce-bench/bin/." "$STAGE/bin/"
scp -q -r "$BENCH:/opt/ce-bench/share" "$STAGE/share"
# DMR voice clips for the callsign announcement (DMRGateway Audio, GPL-2.0, G4KLX)
mkdir -p "$STAGE/share/dmr-audio" && cp share/dmr-audio/*.ambe share/dmr-audio/*.indx "$STAGE/share/dmr-audio/"
cp -r "$ROOT/image" "$STAGE/image"
ls "$STAGE/bin"

echo "== install on $TARGET"
ssh "$TARGET" 'rm -rf /tmp/qrv-deploy && mkdir -p /tmp/qrv-deploy'
scp -q -r "$STAGE/." "$TARGET:/tmp/qrv-deploy/"
ssh "$TARGET" 'cd /tmp/qrv-deploy && sudo bash image/install.sh bin share && sudo systemctl daemon-reload &&
  sudo systemctl restart ce-pid && sleep 6 && systemctl is-active ce-pid ce-mmdvmhost &&
  curl -s localhost/api/health; echo; rm -rf /tmp/qrv-deploy'
