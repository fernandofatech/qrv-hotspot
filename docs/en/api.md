---
title: HTTP API
description: The JSON API behind the QRV panel, for scripts and home automation.
---

# HTTP API

Everything the panel does goes through a JSON API on port 80. Reading is open on your network;
anything that changes the hotspot needs the admin password (HTTP Basic, user `admin`) **and** the
header `X-QRV: 1` (against cross-site requests).

```bash
curl http://pi/api/status
curl -u admin:PASSWORD -H 'X-QRV: 1' -H 'Content-Type: application/json' \
     -d '{"mode":"DMR","target":"91","action":"link"}' http://pi/api/control
```

## Read

| Endpoint | Returns |
|---|---|
| `GET /api/health` | version, architecture, size of the ID database, whether a password is set |
| `GET /api/status` | host, modem, modes (enabled, link, target, on air), today |
| `GET /api/live` | current calls, last heard, meters |
| `GET /api/events` | Server-Sent Events: every change, pushed |
| `GET /api/history?q=&limit=` | call history |
| `GET /api/lookup/{id}`, `/api/person/{id}` | DMR ID → callsign, name, city |
| `GET /api/tg/{id}` | BrandMeister talkgroup name |
| `GET /api/reflectors/{mode}?q=` | lists: `dmr`, `xlx`, `dstar`, `ysf`, `p25`, `nxdn`, `m17` |
| `GET /api/networks` | DMR masters |
| `GET /api/bm` | talkgroups of the hotspot on BrandMeister |
| `GET /api/codeplug` | channels |
| `GET /api/crossmode` | bridge state |
| `GET /metrics` | Prometheus (when on) |

## Admin

| Endpoint | Body |
|---|---|
| `GET/POST /api/settings` | the whole settings object (secrets come back masked; masked = unchanged) |
| `POST /api/control` | `{"mode":"DMR|XLX|D-Star|YSF|P25|NXDN|M17|DMR-NET","target":"…","action":"link|unlink"}` |
| `POST /api/bm` | `{"action":"add|remove|drop","tg":724,"slot":0}` |
| `POST /api/codeplug` | `[{"name":"BR","mode":"DMR","target":"724"}, …]` |
| `GET/POST /api/profiles` | memories: list, `{"action":"save|apply|delete","name":"home"}` |
| `POST /api/command` | raw remote command to a gateway |
| `GET /api/plan` | TG automation state |
| `GET /api/diag` | network diagnostics |
| `GET /api/logs`, `/api/logs/stream`, `/api/logs/download` | logs |
| `GET /api/backup`, `POST /api/restore` | backup file |
| `GET/POST /api/wifi` | Wi-Fi networks |
| `GET/POST /api/modem/firmware` | firmware state, `{"file":"…","confirm":"FLASH"}` |
| `POST /api/system` | `{"action":"restart_modem|reboot|poweroff|update_lists"}` |
| `POST /api/restart` | restart the radio programs |
| `POST /api/password` | `{"current":"…","new":"…"}` |
| `POST /api/notify/test` | Telegram test |
