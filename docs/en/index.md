---
title: QRV Hotspot
description: Open-source digital voice hotspot for the Raspberry Pi with an MMDVM modem.
---

# QRV Hotspot

**An open-source digital voice hotspot for the Raspberry Pi with an MMDVM modem.** It runs the
official, unmodified [G4KLX](https://github.com/g4klx) programs (MMDVM-Host and the gateways) and
replaces everything around them with one small daemon and a web panel that looks and works like a
radio.

![QRV radio panel](../img/web/radio-desktop.png){ loading=lazy }

It comes from the community of the
[ESP32 MMDVM Hotspot Community Edition](https://hotspot.moretes.com/): same ideas, same languages,
for those who already have a Pi with a hat (Pi-Star, WPSD or a ZUMspot kit) and want something
modern on it.

[Install :material-download:](install.md){ .md-button .md-button--primary }
[See it working :material-radio-handheld:](panel.md){ .md-button }

## What you get

<div class="grid cards" markdown>

-   :material-radio-tower: **Every mode of the modem**

    DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX), D-Star, System Fusion (YSF/FCS),
    P25, NXDN, **M17**, POCSAG (DAPNET) and APRS. Turn each one on with a switch.

-   :material-tune-variant: **A radio on the screen**

    Front panel with LCD, keys, signal and power meters, VFO and MEM (codeplug), a command line
    and keyboard shortcuts. Fits one screen on a phone, a tablet or a computer.

-   :material-swap-horizontal: **Cross-mode C4FM to DMR**

    Talk on a Yaesu and be heard on a BrandMeister talkgroup, and back, with no vocoder: the
    AMBE+2 voice is re-wrapped, not transcoded.

-   :material-account-voice: **Voice announcements**

    After each network call the hotspot says the callsign of who talked, on your radio only.

-   :material-chip: **Modem firmware from the browser**

    Back up and update the STM32 of the hat (MMDVM_HS 1.6 with M17) with the log on screen.

-   :material-undo-variant: **Reversible**

    Installs next to Pi-Star or WPSD. `sudo qrv on` switches, `sudo qrv off` puts the old image
    back exactly as it was.

</div>

## How it works, in one picture

```mermaid
flowchart LR
  R((Your radio)) <-- RF --> M[MMDVM modem<br/>hat on the Pi]
  M <-- UART --> H[MMDVM-Host<br/>G4KLX]
  H <-- UDP --> G[Gateways<br/>DMR · YSF · D-Star · P25 · NXDN · M17]
  G <--> N[(Networks<br/>BrandMeister, reflectors)]
  H -- MQTT/JSON --> D[ce-pid<br/>QRV daemon]
  G -- MQTT/JSON --> D
  D --> W[Web panel<br/>phone / PC]
  D --> O[OLED]
  D -. writes .ini .-> H
  D -. writes .ini .-> G
```

The radio programs are the upstream ones, pinned to known commits and unmodified. `ce-pid` (Go,
no dependencies) reads what they publish over MQTT, writes their configuration from one settings
file, keeps the history, drives the display and serves the panel. Details in
[Architecture](architecture.md).

## Hardware

| Part | Tested | Should work |
|---|---|---|
| Computer | Raspberry Pi Zero 2 W, Pi 3 B+ | Pi 3, Pi 4, Pi 5, Zero W (slow) |
| Modem | MMDVM_HS_Hat 14.7456 MHz (simplex) | Dual Hat (duplex), ZUMspot RPi, Nano hotSPOT, any MMDVM on USB |
| System | Raspberry Pi OS 32-bit (Trixie, Bookworm), WPSD, Pi-Star 4 | other Debian-based armhf |
| Display | SSD1306 / SH1106 OLED 128×64 on I2C | |

!!! note "Not affiliated"
    QRV is not affiliated with Pi-Star, WPSD or any hardware maker and contains none of their
    code. The radio programs are G4KLX's, the modem firmware is CA6JAU's. See [Credits](credits.md).
