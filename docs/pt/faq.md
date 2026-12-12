---
title: Perguntas frequentes
description: Perguntas frequentes sobre o QRV Hotspot.
---

# Perguntas frequentes

**É gratuito?** Sim. O QRV é GPL-2.0-or-later, os programas de rádio e o firmware do modem são
GPL-2.0.

**Ele substitui o Pi-Star / WPSD?** Pode substituir, mas não precisa: ele se instala ao lado deles e
o `qrv off` traz os dois de volta.

**É um fork do Pi-Star ou do WPSD?** Não. É outro código, escrito do zero; o único ponto em comum
são os programas do G4KLX que todo hotspot MMDVM roda.

**Qual modem?** Qualquer MMDVM ou MMDVM_HS na UART do Pi ou via USB. O painel grava o firmware de
hats GPIO (MMDVM_HS_Hat, Dual Hat).

**Raspberry Pi OS de 64 bits?** Ainda não: a release é armhf (32 bits), como o Pi-Star e o WPSD.

**Funciona sem internet?** O rádio, o painel e o histórico rodam localmente; as redes, claro,
precisam de internet.

**Ele manda dados para algum lugar?** Não há telemetria. Ele baixa listas públicas (refletores, IDs
DMR, nomes dos talkgroups do BrandMeister) uma vez por dia e só fala com as redes que você
configurar.

**Qual a relação com o ESP32 Hotspot CE?** A mesma comunidade e as mesmas ideias. O CE é um hotspot
num ESP32 com tela própria; o QRV é para quem já tem um Pi com hat.
