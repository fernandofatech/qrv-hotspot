---
title: Modes
description: The digital modes QRV handles and what each needs.
---

# Modes

An MMDVM_HS hat (ADF7021) does every mode below. Each one is a card in **Menu** with a switch; only
the gateways of the modes that are on run. FM and AX.25 need a full MMDVM board and are left out.

| Mode | Radios | Network | Needs |
|---|---|---|---|
| [DMR](dmr.md) | Motorola, Hytera, Anytone, TYT, Radioddity, Kenwood… | BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX | DMR ID, hotspot password of the network |
| [D-Star](dstar.md) | Icom, Kenwood | REF, XRF, DCS, XLX reflectors, ircDDB | callsign up to 7 characters |
| [System Fusion](ysf.md) | Yaesu | YSF and FCS rooms, Wires-X | DMR ID (for the gateway) |
| [P25](p25-nxdn.md) | Motorola, Kenwood, Harris | P25 talkgroup reflectors | DMR ID |
| [NXDN](p25-nxdn.md) | Kenwood, Icom | NXDN talkgroup reflectors | NXDN ID (radioid.net) |
| [M17](m17.md) | OpenRTX, Module17, CS7000-M17, M17-modded MD-380 | M17 reflectors (mrefd) | modem firmware with M17 (1.6+) |
| [POCSAG](pocsag-aprs.md) | pagers | DAPNET | DAPNET account and AuthKey |
| [APRS](pocsag-aprs.md) | – | APRS-IS | – (position of the hotspot) |

When the hotspot hears a mode on RF it stays in it for **RF hang** seconds (default 300) so the
reply comes back in the same mode; network traffic holds it for **net hang** (default 5). Both are
under **Menu → Station**.

The [command line](../command-line.md) links any mode: `91`, `ysf brazil`, `dcs001 c`,
`p25 724`, `nxdn 7245`, `m17 m17-m17 c`.
