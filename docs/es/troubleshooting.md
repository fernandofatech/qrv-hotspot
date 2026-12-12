---
title: Solución de problemas
description: Problemas comunes de QRV Hotspot y cómo resolverlos.
---

# Solución de problemas

Empieza por **Sistema → Diagnóstico → TEST** y **Sistema → Logs** (filtra por programa o texto). Por SSH: `qrv status`, `journalctl -u ce-pid -u ce-mmdvmhost -f`, `tail -f
/var/log/qrv/MMDVM-$(date -u +%F).log`.

## El panel dice "modem not answering"

- Otro programa ocupa el puerto serie: `qrv status` (la imagen anterior debe estar detenida; `sudo qrv on`
  la detiene).
- Puerto equivocado: los hats usan `/dev/ttyAMA0`; con Bluetooth activo, la Pi 3/4/Zero 2 W necesita
  `dtoverlay=miniuart-bt` (o `disable-bt`) en `/boot/firmware/config.txt`.
- **RST** reinicia el módem; después de una actualización de firmware dale 10 s.

## La radio escucha al hotspot, el hotspot no escucha a la radio

Desvío de frecuencia. Transmite y mira el BER en el medidor RX; ajusta **Menú → Módem → RX offset**
en pasos de 100 Hz hasta que el BER quede por debajo de 1 %.

## Red DMR "failed"

- Contraseña de hotspot equivocada (BrandMeister: SelfCare → hotspot security).
- El ID con sufijo no es tuyo, u otro hotspot lo usa.
- En BrandMeister, `MSTNAK` justo después del login significa que el master rechazó la configuración.

## YSF / P25 / NXDN no arrancan

Necesitan tu DMR ID en **Menú → Estación**. NXDN necesita un NXDN ID programado en la radio.

## No se puede activar M17

"The modem firmware v1.5.2 has no M17": actualízalo en **Sistema → Firmware del módem**.

## El panel va lento en una Zero W

La primera Zero W (un solo núcleo) funciona, pero el mapa y los paneles cuestan. Usa **Vista → densa** y
cierra el mapa.

## Volver a Pi-Star / WPSD

`sudo qrv off`. No se cambió nada de ellos.
