---
title: Pantalla OLED
description: OLED SSD1306 y SH1106 128x64 por I2C.
---

# Pantalla OLED

QRV maneja una OLED **SSD1306** o **SH1106** de 128×64 por I2C con su propio driver (sin Nextion, sin
bibliotecas extra).

![Páginas de la OLED](../img/oled-telas.png){ loading=lazy }

- **Reposo**: indicativo, modo, red, frecuencia, IP y reloj.
- **Llamada**: quién habla (indicativo, nombre, ciudad), talkgroup y su nombre, slot, tiempo.

**Menú → Pantalla**: tipo (ninguna / SSD1306 / SH1106), bus I2C (normalmente 1), dirección (0x3C), girar
180° y brillo.

Activa I2C primero (`sudo raspi-config` → Interface → I2C) y verifica la dirección con
`i2cdetect -y 1`.
