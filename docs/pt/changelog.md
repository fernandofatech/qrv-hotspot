---
title: Histórico de versões
description: Versões do QRV Hotspot.
---

# Histórico de versões

## v1.0.0 (2026-12-12)

Primeira versão pública.

- Todos os modos de um modem MMDVM_HS: DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX),
  D-Star, YSF/FCS, P25, NXDN, **M17**, POCSAG e APRS.
- Painel web com cara de rádio numa tela só: LCD, teclas, medidores de RX/TX/link/CPU, mapa,
  codeplug VFO/MEM, linha de comando e atalhos de teclado. Inglês, português, espanhol, francês,
  italiano, japonês e holandês.
- Cross-mode C4FM ⇄ DMR (BrandMeister) sem vocoder.
- Anúncio por voz do indicativo depois de cada câmbio da rede.
- Talkgroups do BrandMeister pelo painel; agenda, um talkgroup por vez, queda por inatividade.
- Avisos no Telegram, alertas no navegador, Prometheus `/metrics`.
- Backup e atualização do firmware do modem pelo navegador (MMDVM_HS 1.6 com M17).
- OLED SSD1306/SH1106.
- Memórias (perfis), backup/restauração, Wi-Fi.
- Instala ao lado do Pi-Star / WPSD, importa os ajustes deles, `qrv on/off/update`.
