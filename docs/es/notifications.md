---
title: Notificaciones y métricas
description: Informes por Telegram, alertas del navegador para favoritos y un endpoint de Prometheus.
---

# Notificaciones y métricas

## Telegram

**Menú → Alertas**: crea un bot con [@BotFather](https://t.me/BotFather), pega el token, pon el
chat ID y pulsa **Probar**.

| Opción | |
|---|---|
| Talkgroups | informa solo estos (separados por comas); vacío = todos |
| Favoritos | indicativos que siempre se informan y se resaltan en el panel |
| Duración mínima | las llamadas más cortas se ignoran (por defecto 3 s) |
| Cuándo | al final de la llamada (con duración) o cuando empieza |
| Transmisiones propias | informa también las tuyas |
| Horas de silencio | p. ej. `23:00-07:00`: nada en esta ventana |

La misma estación nunca se informa dos veces en un minuto.

## Navegador

Con el panel abierto, los favoritos generan una notificación del navegador (permítela cuando te la pida).

## Prometheus

Activa **Métricas** para exponer `http://<pi>/metrics` sin login (solo conteos, sin indicativos):
llamadas por modo, tiempo de habla, BER, estado de la red, temperatura, carga. Ejemplo de scrape:

```yaml
- job_name: qrv
  static_configs:
    - targets: ["192.168.1.50:80"]
```
