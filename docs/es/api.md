---
title: API HTTP
description: La API JSON detrás del panel de QRV, para scripts y domótica.
---

# API HTTP

Todo lo que hace el panel pasa por una API JSON en el puerto 80. La lectura está abierta en tu red;
lo que cambia el hotspot necesita la contraseña de administrador (HTTP Basic, usuario `admin`) **y** el
encabezado `X-QRV: 1` (contra peticiones entre sitios).

```bash
curl http://pi/api/status
curl -u admin:PASSWORD -H 'X-QRV: 1' -H 'Content-Type: application/json' \
     -d '{"mode":"DMR","target":"91","action":"link"}' http://pi/api/control
```

## Lectura

| Endpoint | Devuelve |
|---|---|
| `GET /api/health` | versión, arquitectura, tamaño de la base de IDs, si hay contraseña definida |
| `GET /api/status` | host, módem, modos (activo, enlace, destino, al aire), hoy |
| `GET /api/live` | llamadas actuales, últimos escuchados, medidores |
| `GET /api/events` | Server-Sent Events: cada cambio, enviado al momento |
| `GET /api/history?q=&limit=` | historial de llamadas |
| `GET /api/lookup/{id}`, `/api/person/{id}` | DMR ID → indicativo, nombre, ciudad |
| `GET /api/tg/{id}` | nombre del talkgroup de BrandMeister |
| `GET /api/reflectors/{mode}?q=` | listas: `dmr`, `xlx`, `dstar`, `ysf`, `p25`, `nxdn`, `m17` |
| `GET /api/networks` | masters DMR |
| `GET /api/bm` | talkgroups del hotspot en BrandMeister |
| `GET /api/codeplug` | canales |
| `GET /api/crossmode` | estado del puente |
| `GET /metrics` | Prometheus (si está activo) |

## Administración

| Endpoint | Cuerpo |
|---|---|
| `GET/POST /api/settings` | el objeto completo de ajustes (los secretos vuelven enmascarados; enmascarado = sin cambios) |
| `POST /api/control` | `{"mode":"DMR|XLX|D-Star|YSF|P25|NXDN|M17|DMR-NET","target":"…","action":"link|unlink"}` |
| `POST /api/bm` | `{"action":"add|remove|drop","tg":724,"slot":0}` |
| `POST /api/codeplug` | `[{"name":"BR","mode":"DMR","target":"724"}, …]` |
| `GET/POST /api/profiles` | memorias: lista, `{"action":"save|apply|delete","name":"home"}` |
| `POST /api/command` | comando remoto en bruto a un gateway |
| `GET /api/plan` | estado de la automatización de TG |
| `GET /api/diag` | diagnóstico de red |
| `GET /api/logs`, `/api/logs/stream`, `/api/logs/download` | logs |
| `GET /api/backup`, `POST /api/restore` | archivo de respaldo |
| `GET/POST /api/wifi` | redes Wi-Fi |
| `GET/POST /api/modem/firmware` | estado del firmware, `{"file":"…","confirm":"FLASH"}` |
| `POST /api/system` | `{"action":"restart_modem|reboot|poweroff|update_lists"}` |
| `POST /api/restart` | reinicia los programas de radio |
| `POST /api/password` | `{"current":"…","new":"…"}` |
| `POST /api/notify/test` | prueba de Telegram |
