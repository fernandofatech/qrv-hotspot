---
title: P25 y NXDN
description: Reflectores de talkgroups P25 y NXDN en QRV.
---

# P25 y NXDN

Ambos pasan por gateways de G4KLX (**P25Gateway**, **NXDNGateway**) y funcionan por talkgroup.

| | P25 | NXDN |
|---|---|---|
| Parámetro de radio | NAC (293 es lo habitual en hotspots) | RAN (1) |
| Loro | TG 10 | TG 10 |
| Talkgroups estáticos | enlazados al inicio, separados por comas | igual |
| ID | DMR ID | NXDN ID de radioid.net, programado en la radio |

Transmite en un talkgroup para enlazarlo. En la línea de comandos: `p25 724`, `nxdn 7245`.
