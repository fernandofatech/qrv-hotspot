---
title: Modos
description: Los modos digitales que maneja QRV y lo que necesita cada uno.
---

# Modos

Un hat MMDVM_HS (ADF7021) hace todos los modos de abajo. Cada uno es una tarjeta en **Menú** con un interruptor; solo
corren los gateways de los modos activos. FM y AX.25 necesitan una placa MMDVM completa y quedan fuera.

| Modo | Radios | Red | Necesita |
|---|---|---|---|
| [DMR](dmr.md) | Motorola, Hytera, Anytone, TYT, Radioddity, Kenwood… | BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX | DMR ID, contraseña de hotspot de la red |
| [D-Star](dstar.md) | Icom, Kenwood | reflectores REF, XRF, DCS, XLX, ircDDB | indicativo de hasta 7 caracteres |
| [System Fusion](ysf.md) | Yaesu | salas YSF y FCS, Wires-X | DMR ID (para el gateway) |
| [P25](p25-nxdn.md) | Motorola, Kenwood, Harris | reflectores de talkgroups P25 | DMR ID |
| [NXDN](p25-nxdn.md) | Kenwood, Icom | reflectores de talkgroups NXDN | NXDN ID (radioid.net) |
| [M17](m17.md) | OpenRTX, Module17, CS7000-M17, MD-380 modificado para M17 | reflectores M17 (mrefd) | firmware del módem con M17 (1.6+) |
| [POCSAG](pocsag-aprs.md) | buscapersonas | DAPNET | cuenta DAPNET y AuthKey |
| [APRS](pocsag-aprs.md) | - | APRS-IS | - (posición del hotspot) |

Cuando el hotspot escucha un modo por RF, se queda en él durante **RF hang** segundos (por defecto 300) para que la
respuesta vuelva en el mismo modo; el tráfico de red lo retiene durante **net hang** (por defecto 5). Ambos están
en **Menú → Estación**.

La [línea de comandos](../command-line.md) enlaza cualquier modo: `91`, `ysf brazil`, `dcs001 c`,
`p25 724`, `nxdn 7245`, `m17 m17-m17 c`.
