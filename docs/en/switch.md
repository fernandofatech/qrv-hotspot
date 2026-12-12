---
title: Switch between QRV and Pi-Star / WPSD
description: qrv on, qrv off and qrv status.
---

# Switch between QRV and Pi-Star / WPSD

QRV never removes the image that was on the card. The `qrv` command switches the radio between the
two.

```bash
sudo qrv on       # stop the old image's radio services and start QRV
sudo qrv off      # stop QRV and put the old image back exactly as it was
qrv status        # which side is running
qrv version       # installed QRV version
```

`qrv on` saves, in `/etc/ce-pi/previous-units.txt`, which services of the old image were enabled
and running (MMDVMHost, the gateways, nginx, the Pi-Star / WPSD timers that restart services by
themselves). `qrv off` restores that list and deletes the file.

Both sides use the same modem and port 80, so only one runs at a time.

!!! tip
    Your settings stay in `/etc/ce-pi/settings.json` while QRV is off. Switching back keeps
    everything, including the history.
