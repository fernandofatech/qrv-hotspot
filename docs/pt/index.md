---
title: QRV Hotspot
description: Hotspot de voz digital de código aberto para Raspberry Pi com modem MMDVM.
---

# QRV Hotspot

**Um hotspot de voz digital de código aberto para Raspberry Pi com modem MMDVM.** Ele roda os
programas oficiais e sem modificação do [G4KLX](https://github.com/g4klx) (MMDVM-Host e os
gateways) e troca todo o resto por um daemon pequeno e um painel web que tem cara de rádio e
funciona como um.

![Painel de rádio do QRV](../img/web/radio-desktop.png){ loading=lazy }

Ele nasceu da comunidade do
[ESP32 MMDVM Hotspot Community Edition](https://hotspot.moretes.com/): as mesmas ideias, os mesmos
idiomas, para quem já tem um Pi com hat (Pi-Star, WPSD ou um kit ZUMspot) e quer algo moderno nele.

[Instalar :material-download:](install.md){ .md-button .md-button--primary }
[Ver funcionando :material-radio-handheld:](panel.md){ .md-button }

## O que você ganha

<div class="grid cards" markdown>

-   :material-radio-tower: **Todos os modos do modem**

    DMR (BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX), D-Star, System Fusion (YSF/FCS),
    P25, NXDN, **M17**, POCSAG (DAPNET) e APRS. Cada um liga com uma chave.

-   :material-tune-variant: **Um rádio na tela**

    Painel frontal com LCD, teclas, medidores de sinal e potência, VFO e MEM (codeplug), linha de
    comando e atalhos de teclado. Cabe numa tela só, no celular, no tablet ou no computador.

-   :material-swap-horizontal: **Cross-mode C4FM para DMR**

    Fale num Yaesu e seja ouvido num talkgroup do BrandMeister, e vice-versa, sem vocoder: a voz
    AMBE+2 é reempacotada, não transcodificada.

-   :material-account-voice: **Anúncio por voz**

    Depois de cada câmbio da rede, o hotspot fala o indicativo de quem falou, só no seu rádio.

-   :material-chip: **Firmware do modem pelo navegador**

    Faça backup e atualize o STM32 do hat (MMDVM_HS 1.6 com M17) com o log na tela.

-   :material-undo-variant: **Reversível**

    Instala ao lado do Pi-Star ou do WPSD. `sudo qrv on` troca, `sudo qrv off` devolve a imagem
    antiga exatamente como estava.

</div>

## Como funciona, numa figura

```mermaid
flowchart LR
  R((Seu rádio)) <-- RF --> M[Modem MMDVM<br/>hat no Pi]
  M <-- UART --> H[MMDVM-Host<br/>G4KLX]
  H <-- UDP --> G[Gateways<br/>DMR · YSF · D-Star · P25 · NXDN · M17]
  G <--> N[(Redes<br/>BrandMeister, refletores)]
  H -- MQTT/JSON --> D[ce-pid<br/>daemon do QRV]
  G -- MQTT/JSON --> D
  D --> W[Painel web<br/>celular / PC]
  D --> O[OLED]
  D -. escreve .ini .-> H
  D -. escreve .ini .-> G
```

Os programas de rádio são os do upstream, fixados em commits conhecidos e sem modificação. O
`ce-pid` (Go, sem dependências) lê o que eles publicam via MQTT, escreve a configuração deles a
partir de um único arquivo de ajustes, guarda o histórico, controla o display e serve o painel.
Detalhes em [Arquitetura](architecture.md).

## Hardware

| Peça | Testado | Deve funcionar |
|---|---|---|
| Computador | Raspberry Pi Zero 2 W, Pi 3 B+ | Pi 3, Pi 4, Pi 5, Zero W (lento) |
| Modem | MMDVM_HS_Hat 14.7456 MHz (simplex) | Dual Hat (duplex), ZUMspot RPi, Nano hotSPOT, qualquer MMDVM via USB |
| Sistema | Raspberry Pi OS 32 bits (Trixie, Bookworm), WPSD, Pi-Star 4 | outros armhf baseados em Debian |
| Display | OLED SSD1306 / SH1106 128×64 em I2C | |

!!! note "Sem vínculo"
    O QRV não tem vínculo com o Pi-Star, o WPSD ou qualquer fabricante de hardware e não contém
    código deles. Os programas de rádio são do G4KLX, o firmware do modem é do CA6JAU. Veja
    [Créditos](credits.md).
