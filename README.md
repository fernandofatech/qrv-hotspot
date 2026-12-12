# Hotspot CE Pi (working name)

An open-source digital voice hotspot stack for the Raspberry Pi with an MMDVM modem, from the
community behind the [ESP32 MMDVM Hotspot Community Edition](https://github.com/fernandofatech/esp32-mmdvm-hotspot-ce).

**Status: planning.** Nothing here is ready to flash yet. The study (in Portuguese) is in
[docs/estudo.md](docs/estudo.md).

## Idea

- Upstream [MMDVM-Host](https://github.com/g4klx/MMDVM-Host) and gateways (GPL-2.0), unmodified and
  pinned, talking MQTT/JSON.
- One small daemon (`ce-pid`, Go) that reads that MQTT stream, writes the configuration, keeps the
  history, drives the display and the buttons, and serves a web app.
- A web app (PWA) for phone, tablet and computer, in the same seven languages as the ESP32 CE.
- Every network and mode the modem supports: BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX,
  YSF/FCS, D-Star, P25, NXDN, M17, POCSAG, APRS.

## Layout

| Folder | What goes there |
|---|---|
| `daemon/` | `ce-pid`, the Go daemon |
| `web/` | the web app |
| `display/` | display layouts and fonts |
| `image/` | building a ready-to-flash SD image |
| `bench/` | test bench scripts (pinned upstream builds, MQTT captures) |
| `docs/` | study and documentation |

## Not affiliated

Not affiliated with Pi-Star or WPSD and contains none of their code. Compatible with MMDVM and
MMDVM_HS modems.

## License

GPL-2.0-or-later (proposed). See [docs/estudo.md](docs/estudo.md), section 3.
