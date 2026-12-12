---
title: Display OLED
description: OLED SSD1306 e SH1106 128x64 em I2C.
---

# Display OLED

O QRV controla um OLED 128×64 **SSD1306** ou **SH1106** em I2C com driver próprio (sem Nextion, sem
bibliotecas extras).

![Telas do OLED](../img/oled-telas.png){ loading=lazy }

- **Em espera**: indicativo, modo, rede, frequência, IP e relógio.
- **Chamada**: quem está falando (indicativo, nome, cidade), talkgroup e o nome dele, slot, tempo.

**Menu → Visor**: tipo (nenhum / SSD1306 / SH1106), barramento I2C (normalmente 1), endereço (0x3C),
girar 180° e brilho.

Ative o I2C antes (`sudo raspi-config` → Interface → I2C) e confira o endereço com
`i2cdetect -y 1`.
