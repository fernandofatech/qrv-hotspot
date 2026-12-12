---
title: Codeplug, VFO y memorias
description: Canales con nombre en todos los modos, recuperados en un paso, y memorias que cambian toda la configuración.
---

# Codeplug, VFO y memorias

QRV tiene dos formas de guardar favoritos, como una radio.

## Codeplug (canales)

Una lista de canales con nombre, cada uno con un **modo** y un **destino**: un talkgroup DMR, un módulo XLX, un
reflector D-Star o M17 con módulo, una sala YSF, un talkgroup P25 o NXDN. Recuperar un canal envía
**un comando de enlace**: nada se reinicia.

- **V/M** (o ++v++) cambia a **MEM**: las flechas recorren el codeplug en lugar de la lista completa.
- Los dígitos saltan a un canal (++1++ … ++9++, dos dígitos para 10 en adelante).
- **+ CURRENT** guarda a lo que estás enlazado ahora; **+ NEW** abre un canal vacío.
- Hasta 250 canales. Importación y exportación **CSV**: `name,mode,target`.

```csv
name,mode,target
BRASIL,DMR,724
SP,DMR,7242
PARROT,DMR,9990
XLX493E,XLX,493 E
BR-YSF,YSF,Brazil
REF001C,D-Star,REF001 C
M17-M17C,M17,M17-M17 C
```

Se crea un primer codeplug a partir de tus ajustes (tus talkgroups estáticos, XLX, sala inicial de YSF, reflector
D-Star, talkgroups P25/NXDN, reflector M17).

## Memorias (perfiles) { #memories-profiles }

Una memoria es una instantánea de **todos** los ajustes: red, frecuencia, modos. Recuperar una cambia la
configuración y reinicia lo que cambió. Úsalas para "casa" y "portátil", o una memoria por
red. **Sistema → Memorias**, o `mem 2` / `save NAME` en la línea de comandos.
