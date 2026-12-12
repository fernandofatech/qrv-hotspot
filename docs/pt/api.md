---
title: API HTTP
description: A API JSON por trás do painel do QRV, para scripts e automação residencial.
---

# API HTTP

Tudo o que o painel faz passa por uma API JSON na porta 80. A leitura é aberta na sua rede;
qualquer coisa que mude o hotspot exige a senha de administrador (HTTP Basic, usuário `admin`)
**e** o cabeçalho `X-QRV: 1` (contra requisições cross-site).

```bash
curl http://pi/api/status
curl -u admin:PASSWORD -H 'X-QRV: 1' -H 'Content-Type: application/json' \
     -d '{"mode":"DMR","target":"91","action":"link"}' http://pi/api/control
```

## Leitura

| Endpoint | Retorna |
|---|---|
| `GET /api/health` | versão, arquitetura, tamanho da base de IDs, se há senha definida |
| `GET /api/status` | aparelho, modem, modos (ligado, link, destino, no ar), hoje |
| `GET /api/live` | chamadas em curso, últimos ouvidos, medidores |
| `GET /api/events` | Server-Sent Events: cada mudança, enviada na hora |
| `GET /api/history?q=&limit=` | histórico de chamadas |
| `GET /api/lookup/{id}`, `/api/person/{id}` | ID DMR → indicativo, nome, cidade |
| `GET /api/tg/{id}` | nome do talkgroup no BrandMeister |
| `GET /api/reflectors/{mode}?q=` | listas: `dmr`, `xlx`, `dstar`, `ysf`, `p25`, `nxdn`, `m17` |
| `GET /api/networks` | masters DMR |
| `GET /api/bm` | talkgroups do hotspot no BrandMeister |
| `GET /api/codeplug` | canais |
| `GET /api/crossmode` | estado da ponte |
| `GET /metrics` | Prometheus (quando ligado) |

## Administração

| Endpoint | Corpo |
|---|---|
| `GET/POST /api/settings` | o objeto de ajustes inteiro (os segredos voltam mascarados; mascarado = sem mudança) |
| `POST /api/control` | `{"mode":"DMR|XLX|D-Star|YSF|P25|NXDN|M17|DMR-NET","target":"…","action":"link|unlink"}` |
| `POST /api/bm` | `{"action":"add|remove|drop","tg":724,"slot":0}` |
| `POST /api/codeplug` | `[{"name":"BR","mode":"DMR","target":"724"}, …]` |
| `GET/POST /api/profiles` | memórias: lista, `{"action":"save|apply|delete","name":"home"}` |
| `POST /api/command` | comando remoto bruto para um gateway |
| `GET /api/plan` | estado da automação de TG |
| `GET /api/diag` | diagnóstico de rede |
| `GET /api/logs`, `/api/logs/stream`, `/api/logs/download` | logs |
| `GET /api/backup`, `POST /api/restore` | arquivo de backup |
| `GET/POST /api/wifi` | redes Wi-Fi |
| `GET/POST /api/modem/firmware` | estado do firmware, `{"file":"…","confirm":"FLASH"}` |
| `POST /api/system` | `{"action":"restart_modem|reboot|poweroff|update_lists"}` |
| `POST /api/restart` | reinicia os programas de rádio |
| `POST /api/password` | `{"current":"…","new":"…"}` |
| `POST /api/notify/test` | teste do Telegram |
