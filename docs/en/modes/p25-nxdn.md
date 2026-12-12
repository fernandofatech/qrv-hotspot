---
title: P25 and NXDN
description: P25 and NXDN talkgroup reflectors in QRV.
---

# P25 and NXDN

Both go through G4KLX gateways (**P25Gateway**, **NXDNGateway**) and work by talkgroup.

| | P25 | NXDN |
|---|---|---|
| Radio parameter | NAC (293 is the hotspot usual) | RAN (1) |
| Parrot | TG 10 | TG 10 |
| Static talkgroups | linked at start, comma separated | same |
| ID | DMR ID | NXDN ID from radioid.net, programmed in the radio |

Key up on a talkgroup to link it. On the command line: `p25 724`, `nxdn 7245`.
