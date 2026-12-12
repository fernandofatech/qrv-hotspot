#!/usr/bin/env bash
# Test bench: builds pinned upstream MMDVM-Host and DMRGateway and installs a local MQTT broker.
# Run on the bench Pi (Raspberry Pi OS Trixie). Idempotent. Does not start anything on the modem.
set -euo pipefail

PREFIX=${PREFIX:-/opt/ce-bench}
SRC=${SRC:-$HOME/ce-bench-src}
# Pinned upstream commits (update on purpose, never "latest").
MMDVM_HOST_REF=${MMDVM_HOST_REF:-master}
DMRGATEWAY_REF=${DMRGATEWAY_REF:-master}

sudo apt-get update -qq
sudo apt-get install -y -qq git build-essential libmosquitto-dev mosquitto mosquitto-clients \
  libsamplerate0-dev nlohmann-json3-dev libboost-dev bind9-host libcurl4-openssl-dev i2c-tools >/dev/null

mkdir -p "$SRC"
build() { # repo ref binary-path-in-repo [make subdir]
  local repo=$1 ref=$2 bin=$3 dir="$SRC/${1##*/}"
  [ -d "$dir/.git" ] || git clone -q "https://github.com/$repo.git" "$dir"
  git -C "$dir" fetch -q origin
  git -C "$dir" checkout -q "$ref"
  git -C "$dir" pull -q --ff-only 2>/dev/null || true
  local sub=${4:-}
  [ -n "${SKIP_BUILT:-}" ] && [ -x "$PREFIX/bin/${bin##*/}" ] && { echo "skip ${bin##*/}"; return; }
  make -C "$dir/$sub" -j"${JOBS:-2}" >/dev/null
  sudo install -D -m 755 "$dir/$sub/$bin" "$PREFIX/bin/${bin##*/}"
  echo "$repo $(git -C "$dir" rev-parse --short HEAD) -> $PREFIX/bin/${bin##*/}"
}

build g4klx/MMDVM-Host "$MMDVM_HOST_REF" MMDVM-Host
build g4klx/DMRGateway "$DMRGATEWAY_REF" DMRGateway
build g4klx/YSFClients master YSFGateway YSFGateway
build g4klx/YSFClients master YSFParrot YSFParrot
build g4klx/P25Clients master P25Gateway P25Gateway
build g4klx/P25Clients master P25Parrot P25Parrot
build g4klx/NXDNClients master NXDNGateway NXDNGateway
build g4klx/NXDNClients master NXDNParrot NXDNParrot
build g4klx/DAPNETGateway master DAPNETGateway
build g4klx/APRSGateway master APRSGateway
build g4klx/MMDVMCal master MMDVMCal
build g4klx/DStarGateway master DStarGateway/dstargateway

# Read-only data the gateways need at run time, shipped next to the binaries.
sudo install -d "$PREFIX/share/dstargateway"
sudo install -m 644 "$SRC/YSFClients/YSFGateway/FCSRooms.txt" "$PREFIX/share/"
sudo cp "$SRC"/DStarGateway/Data/*.ambe "$SRC"/DStarGateway/Data/*.indx "$PREFIX/share/dstargateway/"

# Broker only on localhost.
echo -e "listener 1883 127.0.0.1\nallow_anonymous true" | sudo tee /etc/mosquitto/conf.d/ce-bench.conf >/dev/null
sudo systemctl enable --now mosquitto >/dev/null
sudo systemctl restart mosquitto
echo "mosquitto: $(systemctl is-active mosquitto)"
