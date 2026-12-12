#!/bin/bash
# QRV Hotspot installer: downloads a release, checks its SHA-256 and installs it next to the image
# that is on the card (Pi-Star, WPSD or plain Raspberry Pi OS). Nothing is switched on unless you
# pass --on; "sudo qrv on" switches later and "sudo qrv off" puts the old image back.
#
#   curl -fsSL https://github.com/fernandofatech/qrv-hotspot/releases/latest/download/install-qrv.sh | sudo bash
#   ... | sudo bash -s -- --on            install and switch to QRV now
#   ... | sudo bash -s -- --version v1.0.0
set -euo pipefail
REPO=fernandofatech/qrv-hotspot
VER=latest
ON=0
while [ $# -gt 0 ]; do
  case "$1" in
    --on) ON=1 ;;
    --version) VER=$2; shift ;;
    *) echo "unknown option $1"; exit 2 ;;
  esac
  shift
done
[ "$(id -u)" = 0 ] || { echo "run with sudo"; exit 1; }
case "$(dpkg --print-architecture 2>/dev/null)" in
  armhf) ;;
  *) echo "QRV needs a 32-bit Raspberry Pi OS (armhf) for now; this system is $(dpkg --print-architecture)."; exit 1 ;;
esac

if [ "$VER" = latest ]; then
  VER=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -1)
  [ -n "$VER" ] || { echo "could not find the latest release"; exit 1; }
fi
NAME="qrv-$VER-armhf"
URL="https://github.com/$REPO/releases/download/$VER"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
echo "QRV $VER: downloading"
curl -fsSL -o "$TMP/$NAME.tar.gz" "$URL/$NAME.tar.gz"
curl -fsSL -o "$TMP/$NAME.tar.gz.sha256" "$URL/$NAME.tar.gz.sha256"
(cd "$TMP" && sha256sum -c "$NAME.tar.gz.sha256" >/dev/null) || { echo "checksum does not match"; exit 1; }
tar -C "$TMP" -xzf "$TMP/$NAME.tar.gz"

apt-get update -qq || true
# runtime libraries of the upstream programs (names differ between Bookworm and Trixie)
pkgs="mosquitto mosquitto-clients libmosquitto1 libsamplerate0 stm32flash"
for p in libcurl4t64 libcurl4; do apt-cache show $p >/dev/null 2>&1 && { pkgs="$pkgs $p"; break; }; done
apt-get install -y -qq $pkgs >/dev/null

cd "$TMP/$NAME"
bash image/install.sh bin share
cp VERSION /etc/ce-pi/VERSION
systemctl daemon-reload
if [ "$ON" = 1 ]; then
  qrv on
  echo "Open http://$(hostname -I | awk '{print $1}')/ and set a password."
else
  echo "Installed. Switch with: sudo qrv on   (back with: sudo qrv off)"
fi
