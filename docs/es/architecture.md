---
title: Arquitectura
description: "Cómo está armado QRV: programas originales, MQTT, ce-pid, archivos y puertos."
---

# Arquitectura

## Principios

1. **Código de radio original, sin modificar y fijado.** MMDVM-Host, DMRGateway, YSFGateway, P25Gateway,
   NXDNGateway, DStarGateway, M17Gateway, DAPNETGateway y APRSGateway son de G4KLX, compilados desde
   commits conocidos (`SOURCES.txt` en cada versión). Sin parches.
2. **Un pequeño daemon alrededor.** `ce-pid` es un único binario estático en Go sin dependencias
   fuera de la biblioteca estándar. Nunca está en el camino de la voz, salvo donde agrega algo
   (anuncio de voz, modo cruzado) y entonces solo en el enlace local.
3. **Push, nunca polling.** Los programas publican JSON por MQTT en un broker local; el panel recibe un
   flujo de Server-Sent Events. Una Zero 2 W en reposo usa pocos por ciento de CPU con el panel abierto.
4. **Ajustes en un archivo, .ini generados.** `/etc/ce-pi/settings.json` es la verdad; cada .ini se
   escribe a partir de él de forma atómica, y solo se reinicia lo que cambió.
5. **Reversible.** Se instala junto a Pi-Star / WPSD y cambia con `qrv on/off`.

## Procesos

```mermaid
flowchart TB
  subgraph Pi
    MQ[(mosquitto<br/>127.0.0.1:1883)]
    H[MMDVM-Host<br/>o MMDVM-Host-M17]
    DG[DMRGateway]
    YG[YSFGateway] --- YP[YSFParrot]
    PG[P25Gateway] --- PP[P25Parrot]
    NG[NXDNGateway] --- NP[NXDNParrot]
    SG[DStarGateway]
    MG[M17Gateway]
    AG[APRSGateway]
    PA[DAPNETGateway]
    D[ce-pid :80]
  end
  Modem[[Módem MMDVM<br/>/dev/ttyAMA0]] --- H
  H <-->|62034⇄62033 / 62032⇄62031| D
  D <--> DG
  H <-->|3200⇄4200| YG
  H <-->|32010⇄42020| PG
  H <-->|14021⇄14020| NG
  H <-->|20011⇄20010| SG
  H <-->|17011⇄17010| MG
  H <-->|3800⇄4800| PA
  H & DG & YG & PG & NG & SG & AG & PA -- JSON / log --> MQ --> D
  MG -. archivo de log + UDP 6076 .- D
  D -->|SSE| Browser((Navegador))
  D --> OLED[[OLED I2C]]
```

| Unidad | Programa | Corre cuando |
|---|---|---|
| `ce-pid` | daemon QRV | siempre (con `qrv on`) |
| `ce-mmdvmhost` | MMDVM-Host (`$CORE` de `core.env`) | siempre |
| `ce-dmrgateway` | DMRGateway | DMR activo |
| `ce-dstargateway` | DStarGateway | D-Star activo |
| `ce-ysfgateway`, `ce-ysfparrot` | YSFGateway, YSFParrot | YSF activo |
| `ce-p25gateway`, `ce-p25parrot` | P25Gateway, P25Parrot | P25 activo |
| `ce-nxdngateway`, `ce-nxdnparrot` | NXDNGateway, NXDNParrot | NXDN activo |
| `ce-m17gateway` | M17Gateway | M17 activo |
| `ce-dapnetgateway` | DAPNETGateway | POCSAG activo con AuthKey |
| `ce-aprsgateway` | APRSGateway | APRS activo |

## Dentro de ce-pid

| Paquete | Hace |
|---|---|
| `internal/mqtt` | cliente MQTT 3.1.1 (QoS 0), reconecta |
| `internal/state` | convierte el JSON de MMDVM-Host en llamadas, últimos escuchados, hoy, historial |
| `internal/config` | ajustes, validación, cada .ini, importación desde Pi-Star/WPSD |
| `internal/catalog` | masters DMR, listas de reflectores, nombres de talkgroups de BrandMeister |
| `internal/dmr` | interfaz aérea DMR: bursts, BPTC, LC, EMB, paquetes DMRD (ETSI TS 102 361) |
| `internal/ysf`, `internal/ambe` | tramas YSF y conversión de FEC AMBE+2 para el modo cruzado |
| `internal/homebrew` | cliente del protocolo de repetidora Homebrew (el login del modo cruzado) |
| `internal/voice` | deletrea palabras con los clips AMBE de DMRGateway |
| `internal/oled`, `internal/screen` | driver SSD1306/SH1106 y páginas |
| `internal/notify` | Telegram |
| `internal/system` | systemd, datos del host, la base de DMR IDs |
| `internal/geo` | ciudad/estado/país → posición en el mapa |

Todo el código de protocolos se escribió a partir de especificaciones públicas. Nada se copió de Pi-Star, WPSD ni
MMDVM_CM.
