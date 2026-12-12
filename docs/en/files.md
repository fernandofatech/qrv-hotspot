---
title: Files and paths
description: Where QRV keeps programs, settings, data and logs.
---

# Files and paths

| Path | What |
|---|---|
| `/opt/ce-pi/bin/` | `ce-pid` and the upstream programs |
| `/opt/ce-pi/share/` | read-only data: FCS rooms, D-Star/M17/DMR voice clips, modem firmware |
| `/etc/ce-pi/settings.json` | **the settings** (mode 600, secrets inside) |
| `/etc/ce-pi/*.ini` | generated configuration of every program: do not edit, they are rewritten |
| `/etc/ce-pi/core.env` | which MMDVM-Host build runs |
| `/etc/ce-pi/previous-units.txt` | old image services, while QRV is on |
| `/etc/ce-pi/auth` | admin password hash |
| `/var/lib/ce-pi/` | data: history, reflector lists, DMR IDs, codeplug, memories, firmware backups |
| `/var/log/qrv/` | daily logs `MMDVM-YYYY-MM-DD.log`, `DMRGateway-…`, `M17Gateway-…` (kept 7 days) |
| `/etc/systemd/system/ce-*.service` | units |
| `/usr/local/bin/qrv` | the switch / update command |

The daily logs keep the names MMDVM-Host used to write, so tools that follow them (Loki, collectors,
dashboards) keep working.
