---
title: Actualizar
description: Actualiza QRV Hotspot a la última versión.
---

# Actualizar

```bash
sudo qrv update            # latest release
sudo qrv update v1.2.0     # a given version
```

La actualización descarga la versión, verifica su SHA-256, reemplaza los programas y reinicia QRV si
está activo. Se conservan los ajustes, las memorias, el codeplug y el historial.

Las listas de reflectores, los nombres de talkgroups de BrandMeister y la base de DMR IDs se actualizan
solos cada día (**Sistema → Actualizar listas** lo hace en el momento).

El firmware del módem va aparte: ver [Firmware del módem](modem-firmware.md).
