---
title: Notificações e métricas
description: Avisos no Telegram, alertas no navegador para favoritos e um endpoint do Prometheus.
---

# Notificações e métricas

## Telegram

**Menu → Avisos**: crie um bot com o [@BotFather](https://t.me/BotFather), cole o token, ponha o
chat ID e aperte **Mandar um teste**.

| Opção | |
|---|---|
| Talkgroups | avisa só destes (separados por vírgula); vazio = todos |
| Favoritos | indicativos sempre avisados e destacados no painel |
| Duração mínima | chamadas mais curtas são ignoradas (padrão 3 s) |
| Quando | no fim do câmbio (com a duração) ou quando ele começa |
| Meus próprios câmbios | avisa também os seus |
| Horário de silêncio | por exemplo `23:00-07:00`: nada nessa janela |

A mesma estação nunca é avisada duas vezes no mesmo minuto.

## Navegador

Com o painel aberto, os favoritos geram uma notificação no navegador (permita quando ele pedir).

## Prometheus

Ligue **Prometheus /metrics** para expor `http://<pi>/metrics` sem login (só contagens, sem indicativos):
chamadas por modo, tempo de fala, BER, estado da rede, temperatura, carga. Exemplo de scrape:

```yaml
- job_name: qrv
  static_configs:
    - targets: ["192.168.1.50:80"]
```
