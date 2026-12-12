---
title: Troubleshooting
description: Common problems with QRV Hotspot and how to fix them.
---

# Troubleshooting

Start with **System → Diagnostics → TEST** and **System → Logs** (filter by program or text). From SSH: `qrv status`, `journalctl -u ce-pid -u ce-mmdvmhost -f`, `tail -f
/var/log/qrv/MMDVM-$(date -u +%F).log`.

## The panel says "modem not answering"

- Another program holds the serial port: `qrv status` (the old image must be stopped; `sudo qrv on`
  stops it).
- Wrong port: hats use `/dev/ttyAMA0`; with Bluetooth on, the Pi 3/4/Zero 2 W needs
  `dtoverlay=miniuart-bt` (or `disable-bt`) in `/boot/firmware/config.txt`.
- **RST** resets the modem; after a firmware update give it 10 s.

## The radio hears the hotspot, the hotspot does not hear the radio

Frequency offset. Key up and look at the BER on the RX meter; adjust **Menu → Modem → RX offset**
in steps of 100 Hz until the BER is under 1 %.

## DMR network "failed"

- Wrong hotspot password (BrandMeister: SelfCare → hotspot security).
- The ID with suffix is not yours, or another hotspot uses it.
- On BrandMeister, `MSTNAK` right after login means the master refused the configuration.

## YSF / P25 / NXDN do not start

They need your DMR ID in **Menu → Station**. NXDN needs an NXDN ID programmed in the radio.

## M17 cannot be turned on

"The modem firmware v1.5.2 has no M17": update it under **System → Modem firmware**.

## The panel is slow on a Zero W

The first Zero W (single core) works, but the map and the panes cost. Use **View → dense** and
close the map.

## Go back to Pi-Star / WPSD

`sudo qrv off`. Nothing of theirs was changed.
