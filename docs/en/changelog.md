---
title: Changelog
description: Releases of QRV Hotspot.
---

# Changelog

## v1.0.0 (2026-12-12)

First public release.

- Every mode of an MMDVM_HS modem: DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX),
  D-Star, YSF/FCS, P25, NXDN, **M17**, POCSAG and APRS.
- Radio-style web panel on one screen: LCD, keys, RX/TX/link/CPU meters, map, VFO/MEM codeplug,
  command line and keyboard shortcuts. English, Portuguese, Spanish, French, Italian, Japanese and
  Dutch.
- Cross-mode C4FM ⇄ DMR (BrandMeister) without a vocoder.
- Voice announcement of the callsign after each network call.
- BrandMeister talkgroups from the panel; schedule, one talkgroup at a time, idle drop.
- Telegram reports, browser alerts, Prometheus `/metrics`.
- Modem firmware backup and update from the browser (MMDVM_HS 1.6 with M17).
- OLED SSD1306/SH1106.
- Memories (profiles), backup/restore, Wi-Fi.
- Installs next to Pi-Star / WPSD, imports their settings, `qrv on/off/update`.
