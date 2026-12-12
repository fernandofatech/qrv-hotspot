---
title: Cambiar entre QRV y Pi-Star / WPSD
description: qrv on, qrv off y qrv status.
---

# Cambiar entre QRV y Pi-Star / WPSD

QRV nunca borra la imagen que había en la tarjeta. El comando `qrv` cambia la radio entre las
dos.

```bash
sudo qrv on       # stop the old image's radio services and start QRV
sudo qrv off      # stop QRV and put the old image back exactly as it was
qrv status        # which side is running
qrv version       # installed QRV version
```

`qrv on` guarda en `/etc/ce-pi/previous-units.txt` qué servicios de la imagen anterior estaban habilitados
y corriendo (MMDVMHost, los gateways, nginx, los timers de Pi-Star / WPSD que reinician servicios por
su cuenta). `qrv off` restaura esa lista y borra el archivo.

Los dos lados usan el mismo módem y el puerto 80, así que solo corre uno a la vez.

!!! tip
    Tus ajustes quedan en `/etc/ce-pi/settings.json` mientras QRV está apagado. Al volver se conserva
    todo, incluido el historial.
