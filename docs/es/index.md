---
title: QRV Hotspot
description: Hotspot de voz digital de código abierto para la Raspberry Pi con un módem MMDVM.
---

# QRV Hotspot

**Un hotspot de voz digital de código abierto para la Raspberry Pi con un módem MMDVM.** Ejecuta los
programas oficiales y sin modificar de [G4KLX](https://github.com/g4klx) (MMDVM-Host y los gateways) y
reemplaza todo lo que los rodea por un pequeño daemon y un panel web que se ve y funciona como una
radio.

![Panel de radio QRV](../img/web/radio-desktop.png){ loading=lazy }

Nace de la comunidad del
[ESP32 MMDVM Hotspot Community Edition](https://hotspot.moretes.com/): las mismas ideas, los mismos idiomas,
para quien ya tiene una Pi con un hat (Pi-Star, WPSD o un kit ZUMspot) y quiere algo
moderno en ella.

[Instalar :material-download:](install.md){ .md-button .md-button--primary }
[Verlo funcionando :material-radio-handheld:](panel.md){ .md-button }

## Qué obtienes

<div class="grid cards" markdown>

-   :material-radio-tower: **Todos los modos del módem**

    DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX), D-Star, System Fusion (YSF/FCS),
    P25, NXDN, **M17**, POCSAG (DAPNET) y APRS. Cada uno se enciende con un interruptor.

-   :material-tune-variant: **Una radio en la pantalla**

    Panel frontal con LCD, teclas, medidores de señal y potencia, VFO y MEM (codeplug), una línea de
    comandos y atajos de teclado. Cabe en una pantalla de teléfono, tableta o computadora.

-   :material-swap-horizontal: **Modo cruzado C4FM a DMR**

    Habla en un Yaesu y te escuchan en un talkgroup de BrandMeister, y al revés, sin vocoder: la
    voz AMBE+2 se reempaqueta, no se transcodifica.

-   :material-account-voice: **Anuncios de voz**

    Después de cada llamada de red, el hotspot dice el indicativo de quien habló, solo en tu radio.

-   :material-chip: **Firmware del módem desde el navegador**

    Respalda y actualiza el STM32 del hat (MMDVM_HS 1.6 con M17) con el log en pantalla.

-   :material-undo-variant: **Reversible**

    Se instala junto a Pi-Star o WPSD. `sudo qrv on` cambia, `sudo qrv off` devuelve la imagen anterior
    tal como estaba.

</div>

## Cómo funciona, en una imagen

```mermaid
flowchart LR
  R((Tu radio)) <-- RF --> M[Módem MMDVM<br/>hat en la Pi]
  M <-- UART --> H[MMDVM-Host<br/>G4KLX]
  H <-- UDP --> G[Gateways<br/>DMR · YSF · D-Star · P25 · NXDN · M17]
  G <--> N[(Redes<br/>BrandMeister, reflectores)]
  H -- MQTT/JSON --> D[ce-pid<br/>daemon QRV]
  G -- MQTT/JSON --> D
  D --> W[Panel web<br/>teléfono / PC]
  D --> O[OLED]
  D -. escribe .ini .-> H
  D -. escribe .ini .-> G
```

Los programas de radio son los originales, fijados en commits conocidos y sin modificar. `ce-pid` (Go,
sin dependencias) lee lo que publican por MQTT, escribe su configuración desde un único archivo de
ajustes, guarda el historial, maneja la pantalla y sirve el panel. Detalles en
[Arquitectura](architecture.md).

## Hardware

| Pieza | Probado | Debería funcionar |
|---|---|---|
| Computadora | Raspberry Pi Zero 2 W, Pi 3 B+ | Pi 3, Pi 4, Pi 5, Zero W (lenta) |
| Módem | MMDVM_HS_Hat 14.7456 MHz (símplex) | Dual Hat (dúplex), ZUMspot RPi, Nano hotSPOT, cualquier MMDVM por USB |
| Sistema | Raspberry Pi OS 32 bits (Trixie, Bookworm), WPSD, Pi-Star 4 | otros armhf basados en Debian |
| Pantalla | OLED SSD1306 / SH1106 128×64 por I2C | |

!!! note "Sin afiliación"
    QRV no está afiliado a Pi-Star, WPSD ni a ningún fabricante de hardware y no contiene código
    de ellos. Los programas de radio son de G4KLX, el firmware del módem es de CA6JAU. Ver [Créditos](credits.md).
