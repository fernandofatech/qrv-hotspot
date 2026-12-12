#!/usr/bin/env bash
# Builds the MMDVM_HS modem firmware (CA6JAU, GPL-2.0) for the common GPIO hats and installs the
# images with a manifest into $PREFIX/share/firmware, where ce-pid offers them under System >
# Modem firmware. The last stable release (v1.5.2) of the same boards is kept next to them, so a
# modem can always go back. Run on the bench Pi. Needs gcc-arm-none-eabi (installed here).
set -euo pipefail
PREFIX=${PREFIX:-/opt/ce-bench}
SRC=${SRC:-$HOME/ce-bench-src}
REF=${MMDVM_HS_REF:-master}
OUT="$PREFIX/share/firmware"

sudo apt-get install -y -qq gcc-arm-none-eabi libnewlib-arm-none-eabi stm32flash >/dev/null
dir="$SRC/MMDVM_HS"
[ -d "$dir/.git" ] || git clone -q --recursive https://github.com/juribeparada/MMDVM_HS.git "$dir"
git -C "$dir" fetch -q origin && git -C "$dir" checkout -q "$REF" && git -C "$dir" pull -q --ff-only 2>/dev/null || true
git -C "$dir" submodule update -q --init
rev=$(git -C "$dir" rev-parse --short HEAD)
sudo install -d "$OUT"
tmp=$(mktemp)
echo "[" > "$tmp"
first=1
# config header -> board name in the modem description, crystal, output file
while read -r cfg board tcxo file; do
  [ -f "$dir/configs/$cfg" ] || { echo "skip $cfg (not in this release)"; continue; }
  cp "$dir/configs/$cfg" "$dir/Config.h"
  make -C "$dir" clean >/dev/null 2>&1 || true
  make -C "$dir" -j"${JOBS:-2}" >/dev/null
  ver=$(strings "$dir/bin/mmdvm_f1.bin" | grep -o -m1 'v[0-9]\+\.[0-9]\+\.[0-9]\+' || echo "?")
  sudo install -m 644 "$dir/bin/mmdvm_f1.bin" "$OUT/$file"
  [ $first = 1 ] || echo "," >> "$tmp"; first=0
  printf '{"file":"%s","board":"%s","tcxo":"%s","version":"%s","source":"juribeparada/MMDVM_HS %s","m17":true}' \
    "$file" "$board" "$tcxo" "$ver" "$rev" >> "$tmp"
  echo "$board $tcxo MHz $ver -> $OUT/$file"
done <<'EOF'
MMDVM_HS_Hat.h MMDVM_HS_Hat 14.7456 mmdvm_hs_hat_fw.bin
MMDVM_HS_Hat-12mhz.h MMDVM_HS_Hat 12.2880 mmdvm_hs_hat_fw-12mhz.bin
MMDVM_HS_Dual_Hat.h MMDVM_HS_Dual_Hat 14.7456 mmdvm_hs_dual_hat_fw.bin
MMDVM_HS_Dual_Hat-12mhz.h MMDVM_HS_Dual_Hat 12.2880 mmdvm_hs_dual_hat_fw-12mhz.bin
EOF
# The last stable release, to go back to (no M17).
for pair in "mmdvm_hs_hat_fw.bin MMDVM_HS_Hat 14.7456" "mmdvm_hs_hat_fw-12mhz.bin MMDVM_HS_Hat 12.2880" \
            "mmdvm_hs_dual_hat_fw.bin MMDVM_HS_Dual_Hat 14.7456" "mmdvm_hs_dual_hat_fw-12mhz.bin MMDVM_HS_Dual_Hat 12.2880"; do
  set -- $pair
  out="v1.5.2-$1"
  sudo curl -fsSL -o "$OUT/$out" "https://github.com/juribeparada/MMDVM_HS/releases/download/v1.5.2/$1" || continue
  printf ',{"file":"%s","board":"%s","tcxo":"%s","version":"v1.5.2","source":"juribeparada/MMDVM_HS release v1.5.2","m17":false}' \
    "$out" "$2" "$3" >> "$tmp"
done
echo "]" >> "$tmp"
sudo install -m 644 "$tmp" "$OUT/firmware.json"
rm -f "$tmp"
python3 -c "import json;print(len(json.load(open('$OUT/firmware.json'))),'images')"
