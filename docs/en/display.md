---
title: OLED display
description: SSD1306 and SH1106 128x64 OLED on I2C.
---

# OLED display

QRV drives a 128×64 **SSD1306** or **SH1106** OLED on I2C with its own driver (no Nextion, no
extra libraries).

![OLED pages](../img/oled-telas.png){ loading=lazy }

- **Idle**: callsign, mode, network, frequency, IP and clock.
- **Call**: who talks (callsign, name, city), talkgroup and its name, slot, time.

**Menu → Display**: type (none / SSD1306 / SH1106), I2C bus (usually 1), address (0x3C), rotate
180° and brightness.

Enable I2C first (`sudo raspi-config` → Interface → I2C) and check the address with
`i2cdetect -y 1`.
