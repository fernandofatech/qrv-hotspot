# QRV Hotspot

**Open-source digital voice hotspot for the Raspberry Pi with an MMDVM modem.** DMR, D-Star,
System Fusion, P25, NXDN, **M17**, POCSAG and APRS, a web panel that works like a radio, cross-mode
C4FM ⇄ DMR without a vocoder, voice announcements and modem firmware updates from the browser.

**Docs:** <https://fernandofatech.github.io/qrv-hotspot/> (English, Português, Español)

![QRV radio panel](docs/img/web/radio-desktop.png)

## Install

On a Raspberry Pi with an MMDVM hat, running Raspberry Pi OS 32-bit, Pi-Star or WPSD:

```bash
curl -fsSL https://github.com/fernandofatech/qrv-hotspot/releases/latest/download/install-qrv.sh | sudo bash
sudo qrv on
```

Then open `http://<ip-of-the-pi>/`. QRV installs next to Pi-Star / WPSD, imports their settings and
`sudo qrv off` puts them back. Details: [Install](https://fernandofatech.github.io/qrv-hotspot/install/).

## What it is

- The official, unmodified [G4KLX](https://github.com/g4klx) programs (MMDVM-Host and the gateways),
  pinned to known commits.
- `ce-pid`, one small Go daemon (standard library only) that reads them over MQTT, writes their
  configuration, keeps the history, drives the OLED and serves the panel and its JSON API.
- A PWA panel for phone, tablet and computer in seven languages: LCD, keys, RX/TX/link/CPU meters,
  map, VFO/MEM codeplug, command line, keyboard shortcuts.
- Extras written from the specifications: C4FM ⇄ DMR bridge (AMBE+2 re-wrapped, no transcoding),
  callsign announcements in DMR voice, BrandMeister talkgroup automation, Telegram, Prometheus,
  MMDVM_HS firmware backup and update.

## Layout

| Folder | |
|---|---|
| `daemon/` | `ce-pid` (Go) and the embedded web panel |
| `image/` | installer, systemd units, the `qrv` command |
| `bench/` | builds of the upstream programs and the modem firmware, deploy, release |
| `docs/` | this documentation (MkDocs) |
| `share/` | DMR voice clips of DMRGateway (GPL-2.0, G4KLX) |

## License

GPL-2.0-or-later, see [LICENSE](LICENSE). The upstream programs (G4KLX) and the modem firmware
(CA6JAU) are GPL-2.0; each release lists the exact commits in `SOURCES.txt`.

Not affiliated with Pi-Star or WPSD and contains none of their code. From the community of the
[ESP32 MMDVM Hotspot Community Edition](https://hotspot.moretes.com/).
