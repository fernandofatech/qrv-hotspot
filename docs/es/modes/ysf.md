---
title: System Fusion (YSF)
description: Salas YSF y FCS, Wires-X y el puente C4FM a DMR.
---

# System Fusion (YSF)

C4FM pasa por **YSFGateway**: todas las salas YSF de la lista pública y las salas FCS.

**Menú → System Fusion**: la sala al inicio (`Brazil`, `00460`, `FCS00290`), volver a ella tras
inactividad (revert, en minutos) y el passthrough de Wires-X.

## Desde la radio

Pulsa **Wires-X** (DX) en el Yaesu: la lista de salas viene del hotspot y puedes buscar por
nombre. La sala **00001** es el loro. La sala **00002** es el [puente C4FM ⇄ DMR](../crossmode.md) cuando
está activo.

## Desde el panel

`ysf brazil`, `ysf 00460` o `fcs00290` en la línea de comandos.
