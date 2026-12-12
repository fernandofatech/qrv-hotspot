---
title: Anuncios de voz
description: El hotspot deletrea el indicativo de la estación que acaba de hablar, solo en tu radio.
---

# Anuncios de voz

Cuando una estación de la red termina una llamada DMR, el hotspot puede **deletrear su indicativo** a tu radio, en
el mismo slot: "papa uniform two tango quebec foxtrot". Nunca sale a la red.

**Menú → Voz en la radio**:

| Opción | |
|---|---|
| Decir el indicativo después de cada llamada | sí / no |
| Voz | clips en inglés (en_GB) o portugués (pt_PT) |
| Solo después de llamadas de al menos | segundos (por defecto 5): se omiten los kerchunks cortos |
| Solo favoritos | solo los indicativos de la lista de favoritos (Notificaciones) |

Cómo funciona: `ce-pid` se ubica entre MMDVM-Host y DMRGateway en el enlace local (puertos
62034/62033 ⇄ 62032/62031), pasa cada paquete sin cambios y, después de una llamada, reproduce un breve flujo de voz
DMR armado con los clips AMBE+2 que vienen con DMRGateway. Si alguien más empieza a hablar
en los 1,5 s siguientes, el anuncio se omite, y si una llamada empieza durante uno, se corta.
