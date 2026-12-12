#!/bin/bash
# Installs QRV next to whatever image is there. Nothing is switched on: run "sudo qrv on" after.
# usage: sudo ./install.sh <dir with ce-pid and the gateway binaries> [share dir from the bench]
set -euo pipefail
SRC=${1:-.}
SHARE=${2:-$SRC/share}
install -d /opt/ce-pi/bin /opt/ce-pi/share /etc/ce-pi /var/lib/ce-pi/log /var/lib/ce-pi/history
for b in ce-pid MMDVM-Host DMRGateway dstargateway YSFGateway YSFParrot P25Gateway P25Parrot NXDNGateway \
         NXDNParrot DAPNETGateway APRSGateway MMDVMCal MMDVM-Host-M17 M17Gateway; do
  [ -f "$SRC/$b" ] && install -m 755 "$SRC/$b" /opt/ce-pi/bin/
done
# Read-only data of the gateways: FCS rooms (YSF) and the D-Star voice announcements.
[ -d "$SHARE" ] && cp -a "$SHARE"/. /opt/ce-pi/share/
HERE=$(cd "$(dirname "$0")" && pwd)
install -m 644 "$HERE"/systemd/*.service /etc/systemd/system/
install -m 755 "$HERE/qrv" /usr/local/bin/qrv
apt-get install -y -qq mosquitto mosquitto-clients libsamplerate0 stm32flash >/dev/null
printf 'listener 1883 127.0.0.1\nallow_anonymous true\n' > /etc/mosquitto/conf.d/qrv.conf
systemctl daemon-reload
# First run on a hotspot that already has an MMDVM configuration: bring its values over.
if [ ! -f /etc/ce-pi/settings.json ] && [ -f /etc/mmdvmhost ]; then
  /opt/ce-pi/bin/ce-pid -etc /etc/ce-pi -data /var/lib/ce-pi -import /etc/mmdvmhost,/etc/dmrgateway >/dev/null
  echo "imported settings from /etc/mmdvmhost and /etc/dmrgateway"
fi
/opt/ce-pi/bin/ce-pid -etc /etc/ce-pi -data /var/lib/ce-pi -render
echo "QRV installed. Switch with: sudo qrv on   (and back with: sudo qrv off)"
