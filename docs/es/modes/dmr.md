---
title: DMR
description: Redes DMR, talkgroups, XLX y dúplex en QRV.
---

# DMR

DMR pasa por **DMRGateway**. QRV elige la red de la lista pública de masters Homebrew
(BrandMeister, TGIF, FreeDMR, ADN Systems, SystemX, DMR+ y otros), o una personalizada.

## Red

**Menú → DMR**: red, contraseña de hotspot, el ID en esa red (tu DMR ID, o con un sufijo de dos
dígitos para un segundo hotspot), código de color y, para redes estilo FreeDMR, la cadena de **opciones**
(RPTO, p. ej. `TS2=7242;SINGLE=1`).

## Talkgroups

- Transmite en un talkgroup para enlazarlo (dinámico); la llamada privada al **4000** lo suelta.
- La llamada privada al **9990** es el loro.
- En BrandMeister con la API key, ver [BrandMeister](../brandmeister.md).

## XLX por DMR

**Menú → DMR → XLX**: número del reflector, módulo y el talkgroup que lo transporta (6). En la
línea de comandos: `xlx 493 e`. Cambio de módulo por llamada privada al 64000 + módulo (A = 64001).

## Símplex y dúplex

Un hat símplex usa solo el slot 2. Con un Dual Hat activa **Dúplex** (dos frecuencias) y se usan
los dos slots.

## Detalles de la llamada

El panel muestra el talker alias cuando la radio lo envía; si no, el nombre de la base de
RadioID (descargada a diario, cerca de 320 000 IDs). El BER, la pérdida y la duración van al historial.
