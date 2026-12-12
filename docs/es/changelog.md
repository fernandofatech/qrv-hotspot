---
title: Registro de cambios
description: Versiones de QRV Hotspot.
---

# Registro de cambios

## v1.0.0 (2026-12-12)

Primera versión pública.

- Todos los modos de un módem MMDVM_HS: DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX),
  D-Star, YSF/FCS, P25, NXDN, **M17**, POCSAG y APRS.
- Panel web estilo radio en una pantalla: LCD, teclas, medidores RX/TX/enlace/CPU, mapa, codeplug VFO/MEM,
  línea de comandos y atajos de teclado. Inglés, portugués, español, francés, italiano, japonés y
  neerlandés.
- Modo cruzado C4FM ⇄ DMR (BrandMeister) sin vocoder.
- Anuncio de voz del indicativo después de cada llamada de red.
- Talkgroups de BrandMeister desde el panel; horario, un talkgroup a la vez, liberación por inactividad.
- Informes por Telegram, alertas del navegador, Prometheus `/metrics`.
- Respaldo y actualización del firmware del módem desde el navegador (MMDVM_HS 1.6 con M17).
- OLED SSD1306/SH1106.
- Memorias (perfiles), respaldo/restauración, Wi-Fi.
- Se instala junto a Pi-Star / WPSD, importa sus ajustes, `qrv on/off/update`.
