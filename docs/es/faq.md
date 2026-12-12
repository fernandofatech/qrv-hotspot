---
title: Preguntas frecuentes
description: Preguntas frecuentes sobre QRV Hotspot.
---

# Preguntas frecuentes

**¿Es gratis?** Sí. QRV es GPL-2.0-or-later, los programas de radio y el firmware del módem son
GPL-2.0.

**¿Reemplaza a Pi-Star / WPSD?** Puede, pero no tiene por qué: se instala junto a ellos y
`qrv off` los devuelve.

**¿Es un fork de Pi-Star o WPSD?** No. Código distinto, escrito desde cero; lo único en
común son los programas originales de G4KLX que corre todo hotspot MMDVM.

**¿Qué módem?** Cualquier MMDVM o MMDVM_HS en el UART de la Pi o por USB. El panel graba el firmware de los
hats GPIO (MMDVM_HS_Hat, Dual Hat).

**¿Raspberry Pi OS de 64 bits?** Todavía no: la versión es armhf (32 bits), como Pi-Star y WPSD.

**¿Funciona sin internet?** La radio, el panel y el historial corren localmente; las redes
necesitan internet, claro.

**¿Envía datos a algún lado?** Sin telemetría. Descarga listas públicas (reflectores, DMR IDs,
nombres de talkgroups de BrandMeister) una vez al día y solo habla con las redes que configuras.

**¿Qué relación tiene con el ESP32 Hotspot CE?** La misma comunidad y las mismas ideas. El CE es un hotspot
en un ESP32 con su propia pantalla; QRV es para quien ya tiene una Pi con un hat.
