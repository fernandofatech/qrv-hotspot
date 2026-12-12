---
title: P25 e NXDN
description: Refletores de talkgroup P25 e NXDN no QRV.
---

# P25 e NXDN

Os dois passam por gateways do G4KLX (**P25Gateway**, **NXDNGateway**) e funcionam por talkgroup.

| | P25 | NXDN |
|---|---|---|
| Parâmetro do rádio | NAC (293 é o comum em hotspot) | RAN (1) |
| Papagaio | TG 10 | TG 10 |
| Talkgroups estáticos | conectados ao ligar, separados por vírgula | igual |
| ID | ID DMR | ID NXDN do radioid.net, gravado no rádio |

Transmita num talkgroup para conectar. Na linha de comando: `p25 724`, `nxdn 7245`.
