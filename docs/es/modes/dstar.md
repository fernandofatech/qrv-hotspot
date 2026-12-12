---
title: D-Star
description: Reflectores D-Star e ircDDB en QRV.
---

# D-Star

D-Star pasa por **DStarGateway** (G4KLX). Reflectores REF (DPlus), XRF (DExtra), DCS y XLX,
más el enrutamiento de indicativos por **ircDDB**.

**Menú → D-Star**: módulo del hotspot (lo habitual en 70 cm es **B**), el reflector enlazado al inicio
(`REF001 C`, `XLX307 B`, `DCS002 S`) e ircDDB activo o no.

## Desde la radio

Funcionan los comandos UR de siempre: `REF001CL` enlaza, `       U` desenlaza, `       I` pide el estado,
`       E` es la prueba de eco.

## Desde el panel

`dcs001 c` o `ref001 c` en la línea de comandos, o recorre la lista D-Star en el LCD con la letra
del módulo elegida con **MOD**.

Los indicativos de más de 7 caracteres no pueden usar D-Star (el campo del protocolo tiene 8 caracteres con el módulo).
