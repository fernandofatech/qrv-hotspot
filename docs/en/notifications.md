---
title: Notifications and metrics
description: Telegram reports, browser alerts for favourites and a Prometheus endpoint.
---

# Notifications and metrics

## Telegram

**Menu → Alerts**: create a bot with [@BotFather](https://t.me/BotFather), paste the token, put the
chat ID and press **Test**.

| Option | |
|---|---|
| Talkgroups | report only these (comma separated); empty = all |
| Favourites | callsigns always reported and highlighted in the panel |
| Minimum length | shorter calls are ignored (default 3 s) |
| When | at the end of the call (with duration) or when it starts |
| Own transmissions | also report yours |
| Quiet hours | e.g. `23:00-07:00`: nothing in this window |

The same station is never reported twice in a minute.

## Browser

With the panel open, favourites raise a browser notification (allow it when asked).

## Prometheus

Turn on **Metrics** to expose `http://<pi>/metrics` without login (counts only, no callsigns):
calls per mode, talk time, BER, network state, temperature, load. Example scrape:

```yaml
- job_name: qrv
  static_configs:
    - targets: ["192.168.1.50:80"]
```
