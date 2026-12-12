---
title: FAQ
description: Frequently asked questions about QRV Hotspot.
---

# FAQ

**Is it free?** Yes. QRV is GPL-2.0-or-later, the radio programs and the modem firmware are
GPL-2.0.

**Does it replace Pi-Star / WPSD?** It can, but it does not have to: it installs next to them and
`qrv off` brings them back.

**Is it a fork of Pi-Star or WPSD?** No. Different code, written from scratch; the only things in
common are the upstream G4KLX programs that every MMDVM hotspot runs.

**Which modem?** Any MMDVM or MMDVM_HS on the Pi UART or USB. The panel flashes the firmware of
GPIO hats (MMDVM_HS_Hat, Dual Hat).

**64-bit Raspberry Pi OS?** Not yet: the release is armhf (32-bit), like Pi-Star and WPSD.

**Can it run without internet?** The radio, the panel and the history run locally; the networks
need internet, of course.

**Does it send data anywhere?** No telemetry. It downloads public lists (reflectors, DMR IDs,
BrandMeister talkgroup names) once a day and talks only to the networks you set.

**How does it relate to the ESP32 Hotspot CE?** Same community and same ideas. The CE is a hotspot
on an ESP32 with its own screen; QRV is for those who already have a Pi with a hat.
