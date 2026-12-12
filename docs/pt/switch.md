---
title: Alternar entre QRV e Pi-Star / WPSD
description: qrv on, qrv off e qrv status.
---

# Alternar entre QRV e Pi-Star / WPSD

O QRV nunca remove a imagem que estava no cartão. O comando `qrv` alterna o rádio entre os dois.

```bash
sudo qrv on       # stop the old image's radio services and start QRV
sudo qrv off      # stop QRV and put the old image back exactly as it was
qrv status        # which side is running
qrv version       # installed QRV version
```

O `qrv on` guarda, em `/etc/ce-pi/previous-units.txt`, quais serviços da imagem antiga estavam
habilitados e rodando (MMDVMHost, os gateways, nginx, os timers do Pi-Star / WPSD que reiniciam
serviços sozinhos). O `qrv off` restaura essa lista e apaga o arquivo.

Os dois lados usam o mesmo modem e a porta 80, então só um roda por vez.

!!! tip
    Seus ajustes ficam em `/etc/ce-pi/settings.json` enquanto o QRV está desligado. Ao voltar,
    tudo continua lá, inclusive o histórico.
