---
title: Archivos y rutas
description: Dónde guarda QRV los programas, ajustes, datos y logs.
---

# Archivos y rutas

| Ruta | Qué |
|---|---|
| `/opt/ce-pi/bin/` | `ce-pid` y los programas originales |
| `/opt/ce-pi/share/` | datos de solo lectura: salas FCS, clips de voz D-Star/M17/DMR, firmware del módem |
| `/etc/ce-pi/settings.json` | **los ajustes** (modo 600, con secretos dentro) |
| `/etc/ce-pi/*.ini` | configuración generada de cada programa: no la edites, se reescribe |
| `/etc/ce-pi/core.env` | qué compilación de MMDVM-Host corre |
| `/etc/ce-pi/previous-units.txt` | servicios de la imagen anterior, mientras QRV está activo |
| `/etc/ce-pi/auth` | hash de la contraseña de administrador |
| `/var/lib/ce-pi/` | datos: historial, listas de reflectores, DMR IDs, codeplug, memorias, respaldos de firmware |
| `/var/log/qrv/` | logs diarios `MMDVM-YYYY-MM-DD.log`, `DMRGateway-…`, `M17Gateway-…` (se guardan 7 días) |
| `/etc/systemd/system/ce-*.service` | unidades |
| `/usr/local/bin/qrv` | el comando de cambio / actualización |

Los logs diarios mantienen los nombres que usaba MMDVM-Host, así que las herramientas que los siguen (Loki, colectores,
dashboards) siguen funcionando.
