---
title: Architecture
description: How QRV is put together: upstream programs, MQTT, ce-pid, files and ports.
---

# Architecture

## Principles

1. **Upstream radio code, unmodified and pinned.** MMDVM-Host, DMRGateway, YSFGateway, P25Gateway,
   NXDNGateway, DStarGateway, M17Gateway, DAPNETGateway and APRSGateway are G4KLX's, built from
   known commits (`SOURCES.txt` in every release). No patches.
2. **One small daemon around them.** `ce-pid` is a single static Go binary with no dependencies
   outside the standard library. It never sits in the voice path, except where it adds something
   (voice announcement, cross-mode) and then only on the local link.
3. **Push, never polling.** The programs publish JSON over MQTT on a local broker; the panel gets a
   Server-Sent Events stream. A Zero 2 W idles at a few percent of CPU with the panel open.
4. **Settings in one file, .ini generated.** `/etc/ce-pi/settings.json` is the truth; every .ini is
   written from it atomically, and only what changed restarts.
5. **Reversible.** Installs next to Pi-Star / WPSD and switches with `qrv on/off`.

## Processes

```mermaid
flowchart TB
  subgraph Pi
    MQ[(mosquitto<br/>127.0.0.1:1883)]
    H[MMDVM-Host<br/>or MMDVM-Host-M17]
    DG[DMRGateway]
    YG[YSFGateway] --- YP[YSFParrot]
    PG[P25Gateway] --- PP[P25Parrot]
    NG[NXDNGateway] --- NP[NXDNParrot]
    SG[DStarGateway]
    MG[M17Gateway]
    AG[APRSGateway]
    PA[DAPNETGateway]
    D[ce-pid :80]
  end
  Modem[[MMDVM modem<br/>/dev/ttyAMA0]] --- H
  H <-->|62034⇄62033 / 62032⇄62031| D
  D <--> DG
  H <-->|3200⇄4200| YG
  H <-->|32010⇄42020| PG
  H <-->|14021⇄14020| NG
  H <-->|20011⇄20010| SG
  H <-->|17011⇄17010| MG
  H <-->|3800⇄4800| PA
  H & DG & YG & PG & NG & SG & AG & PA -- JSON / log --> MQ --> D
  MG -. log file + UDP 6076 .- D
  D -->|SSE| Browser((Browser))
  D --> OLED[[OLED I2C]]
```

| Unit | Program | Runs when |
|---|---|---|
| `ce-pid` | QRV daemon | always (with `qrv on`) |
| `ce-mmdvmhost` | MMDVM-Host (`$CORE` from `core.env`) | always |
| `ce-dmrgateway` | DMRGateway | DMR on |
| `ce-dstargateway` | DStarGateway | D-Star on |
| `ce-ysfgateway`, `ce-ysfparrot` | YSFGateway, YSFParrot | YSF on |
| `ce-p25gateway`, `ce-p25parrot` | P25Gateway, P25Parrot | P25 on |
| `ce-nxdngateway`, `ce-nxdnparrot` | NXDNGateway, NXDNParrot | NXDN on |
| `ce-m17gateway` | M17Gateway | M17 on |
| `ce-dapnetgateway` | DAPNETGateway | POCSAG on with AuthKey |
| `ce-aprsgateway` | APRSGateway | APRS on |

## Inside ce-pid

| Package | Does |
|---|---|
| `internal/mqtt` | MQTT 3.1.1 client (QoS 0), reconnects |
| `internal/state` | turns MMDVM-Host JSON into calls, last heard, today, history |
| `internal/config` | settings, validation, every .ini, import from Pi-Star/WPSD |
| `internal/catalog` | DMR masters, reflector lists, BrandMeister talkgroup names |
| `internal/dmr` | DMR air interface: bursts, BPTC, LC, EMB, DMRD packets (ETSI TS 102 361) |
| `internal/ysf`, `internal/ambe` | YSF frames and AMBE+2 FEC conversion for the cross-mode |
| `internal/homebrew` | Homebrew repeater protocol client (the cross-mode login) |
| `internal/voice` | spells words from DMRGateway's AMBE clips |
| `internal/oled`, `internal/screen` | SSD1306/SH1106 driver and pages |
| `internal/notify` | Telegram |
| `internal/system` | systemd, host facts, the DMR ID database |
| `internal/geo` | city/state/country → map position |

All protocol code was written from public specifications. None was copied from Pi-Star, WPSD or
MMDVM_CM.
