---
title: Arquitetura
description: "Como o QRV é montado: programas do upstream, MQTT, ce-pid, arquivos e portas."
---

# Arquitetura

## Princípios

1. **Código de rádio do upstream, sem modificação e fixado.** MMDVM-Host, DMRGateway, YSFGateway,
   P25Gateway, NXDNGateway, DStarGateway, M17Gateway, DAPNETGateway e APRSGateway são do G4KLX,
   compilados de commits conhecidos (`SOURCES.txt` em cada release). Sem patches.
2. **Um daemon pequeno em volta deles.** O `ce-pid` é um único binário Go estático, sem
   dependências fora da biblioteca padrão. Ele nunca fica no caminho da voz, exceto onde acrescenta
   algo (anúncio por voz, cross-mode), e mesmo assim só no link local.
3. **Push, nunca polling.** Os programas publicam JSON via MQTT num broker local; o painel recebe
   um fluxo de Server-Sent Events. Um Zero 2 W fica parado em poucos por cento de CPU com o painel
   aberto.
4. **Ajustes num arquivo só, .ini gerados.** `/etc/ce-pi/settings.json` é a verdade; cada .ini é
   escrito a partir dele de forma atômica, e só reinicia o que mudou.
5. **Reversível.** Instala ao lado do Pi-Star / WPSD e alterna com `qrv on/off`.

## Processos

```mermaid
flowchart TB
  subgraph Pi
    MQ[(mosquitto<br/>127.0.0.1:1883)]
    H[MMDVM-Host<br/>ou MMDVM-Host-M17]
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
  Modem[[Modem MMDVM<br/>/dev/ttyAMA0]] --- H
  H <-->|62034⇄62033 / 62032⇄62031| D
  D <--> DG
  H <-->|3200⇄4200| YG
  H <-->|32010⇄42020| PG
  H <-->|14021⇄14020| NG
  H <-->|20011⇄20010| SG
  H <-->|17011⇄17010| MG
  H <-->|3800⇄4800| PA
  H & DG & YG & PG & NG & SG & AG & PA -- JSON / log --> MQ --> D
  MG -. arquivo de log + UDP 6076 .- D
  D -->|SSE| Browser((Navegador))
  D --> OLED[[OLED I2C]]
```

| Unit | Programa | Roda quando |
|---|---|---|
| `ce-pid` | daemon do QRV | sempre (com `qrv on`) |
| `ce-mmdvmhost` | MMDVM-Host (`$CORE` do `core.env`) | sempre |
| `ce-dmrgateway` | DMRGateway | DMR ligado |
| `ce-dstargateway` | DStarGateway | D-Star ligado |
| `ce-ysfgateway`, `ce-ysfparrot` | YSFGateway, YSFParrot | YSF ligado |
| `ce-p25gateway`, `ce-p25parrot` | P25Gateway, P25Parrot | P25 ligado |
| `ce-nxdngateway`, `ce-nxdnparrot` | NXDNGateway, NXDNParrot | NXDN ligado |
| `ce-m17gateway` | M17Gateway | M17 ligado |
| `ce-dapnetgateway` | DAPNETGateway | POCSAG ligado com AuthKey |
| `ce-aprsgateway` | APRSGateway | APRS ligado |

## Por dentro do ce-pid

| Pacote | Faz |
|---|---|
| `internal/mqtt` | cliente MQTT 3.1.1 (QoS 0), reconecta |
| `internal/state` | transforma o JSON do MMDVM-Host em chamadas, últimos ouvidos, hoje, histórico |
| `internal/config` | ajustes, validação, cada .ini, importação do Pi-Star/WPSD |
| `internal/catalog` | masters DMR, listas de refletores, nomes dos talkgroups do BrandMeister |
| `internal/dmr` | interface aérea DMR: bursts, BPTC, LC, EMB, pacotes DMRD (ETSI TS 102 361) |
| `internal/ysf`, `internal/ambe` | quadros YSF e conversão de FEC do AMBE+2 para o cross-mode |
| `internal/homebrew` | cliente do protocolo de repetidora Homebrew (o login do cross-mode) |
| `internal/voice` | soletra palavras com os clipes AMBE do DMRGateway |
| `internal/oled`, `internal/screen` | driver e telas do SSD1306/SH1106 |
| `internal/notify` | Telegram |
| `internal/system` | systemd, dados do aparelho, a base de IDs DMR |
| `internal/geo` | cidade/estado/país → posição no mapa |

Todo o código de protocolo foi escrito a partir de especificações públicas. Nada foi copiado do
Pi-Star, do WPSD ou do MMDVM_CM.
