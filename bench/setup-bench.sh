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
  libsamplerate0-dev nlohmann-json3-dev i2c-tools >/dev/null

mkdir -p "$SRC"
build() { # repo ref binary
  local repo=$1 ref=$2 bin=$3 dir="$SRC/${1##*/}"
  [ -d "$dir/.git" ] || git clone -q "https://github.com/$repo.git" "$dir"
  git -C "$dir" fetch -q origin
  git -C "$dir" checkout -q "$ref"
  git -C "$dir" pull -q --ff-only 2>/dev/null || true
  make -C "$dir" -j"$(nproc)" >/dev/null
  sudo install -D -m 755 "$dir/$bin" "$PREFIX/bin/$bin"
  echo "$repo $(git -C "$dir" rev-parse --short HEAD) -> $PREFIX/bin/$bin"
}

build g4klx/MMDVM-Host "$MMDVM_HOST_REF" MMDVM-Host
build g4klx/DMRGateway "$DMRGATEWAY_REF" DMRGateway

# Broker only on localhost.
echo -e "listener 1883 127.0.0.1\nallow_anonymous true" | sudo tee /etc/mosquitto/conf.d/ce-bench.conf >/dev/null
sudo systemctl enable --now mosquitto >/dev/null
sudo systemctl restart mosquitto
echo "mosquitto: $(systemctl is-active mosquitto)"
