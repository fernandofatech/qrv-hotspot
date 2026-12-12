---
title: Modo cruzado C4FM a DMR
description: Habla en una radio Yaesu System Fusion y te escuchan en un talkgroup de BrandMeister, y al revés, sin vocoder.
---

# Modo cruzado C4FM ⇄ DMR

System Fusion (en el modo V/D 2, "DN") y DMR llevan el mismo códec, **AMBE+2** a
2450 bit/s de voz. Solo cambia la corrección de errores que lo rodea. QRV desempaqueta la voz
de uno y la empaqueta en el otro, trama a trama: **sin vocoder, sin transcodificación, sin pérdida
de calidad**, y corre en una Zero 2 W con pocos por ciento de CPU.

```mermaid
flowchart LR
  Y((Yaesu)) -- C4FM --> H[MMDVM-Host] --> YG[YSFGateway] -- sala 00002 --> C[ce-pid<br/>modo cruzado]
  C -- Homebrew --> BM[(BrandMeister<br/>TG 724)]
  BM --> C --> YG --> H --> Y
```

## Actívalo

**Menú → System Fusion → Modo cruzado**:

1. Activa YSF y DMR (BrandMeister).
2. Elige el **talkgroup** (p. ej. 724).
3. El puente inicia sesión en BrandMeister como **un hotspot extra tuyo**: tu DMR ID con sufijo 16
   (`724546516` para `7245465`). Usa la contraseña de hotspot de la red DMR.
4. Con la API key, QRV deja el talkgroup **estático** en ese equipo por sí solo.

En el Yaesu, conéctate a la sala **00002** ("YSF2DMR") con Wires-X. Lo que dices va al
talkgroup; lo que dice el talkgroup llega a la radio con el indicativo de quien habla.

## Límites

- Solo voz **DN** (modo V/D 2): pon el Yaesu en DN, no en VW (tasa completa).
- Un talkgroup a la vez.
- El puente aparece en BrandMeister como un hotspot con software `20261212` y paquete
  `MMDVM_QRV` (BrandMeister exige ambos formatos).
