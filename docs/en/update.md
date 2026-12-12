---
title: Update
description: Update QRV Hotspot to the latest release.
---

# Update

```bash
sudo qrv update            # latest release
sudo qrv update v1.2.0     # a given version
```

The update downloads the release, checks its SHA-256, replaces the programs and restarts QRV if it
is on. Settings, memories, codeplug and history are kept.

The reflector lists, the BrandMeister talkgroup names and the DMR ID database refresh by
themselves every day (**System → Update lists** does it now).

The modem firmware is separate: see [Modem firmware](modem-firmware.md).
