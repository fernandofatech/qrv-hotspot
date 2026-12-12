---
title: Modos
description: Os modos digitais que o QRV suporta e o que cada um precisa.
---

# Modos

Um hat MMDVM_HS (ADF7021) faz todos os modos abaixo. Cada um é um cartão no **Menu** com uma chave;
só rodam os gateways dos modos ligados. FM e AX.25 precisam de uma placa MMDVM completa e ficaram de
fora.

| Modo | Rádios | Rede | Precisa de |
|---|---|---|---|
| [DMR](dmr.md) | Motorola, Hytera, Anytone, TYT, Radioddity, Kenwood… | BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX | ID DMR, senha de hotspot da rede |
| [D-Star](dstar.md) | Icom, Kenwood | refletores REF, XRF, DCS, XLX, ircDDB | indicativo de até 7 caracteres |
| [System Fusion](ysf.md) | Yaesu | salas YSF e FCS, Wires-X | ID DMR (para o gateway) |
| [P25](p25-nxdn.md) | Motorola, Kenwood, Harris | refletores de talkgroup P25 | ID DMR |
| [NXDN](p25-nxdn.md) | Kenwood, Icom | refletores de talkgroup NXDN | ID NXDN (radioid.net) |
| [M17](m17.md) | OpenRTX, Module17, CS7000-M17, MD-380 modificado para M17 | refletores M17 (mrefd) | firmware do modem com M17 (1.6+) |
| [POCSAG](pocsag-aprs.md) | pagers | DAPNET | conta no DAPNET e AuthKey |
| [APRS](pocsag-aprs.md) | nenhum | APRS-IS | nada (posição do hotspot) |

Quando o hotspot ouve um modo pela RF, ele fica nesse modo por **RF hang** segundos (padrão 300)
para a resposta voltar no mesmo modo; o tráfego da rede segura o modo por **net hang** (padrão 5).
Os dois ficam em **Menu → Estação**.

A [linha de comando](../command-line.md) conecta qualquer modo: `91`, `ysf brazil`, `dcs001 c`,
`p25 724`, `nxdn 7245`, `m17 m17-m17 c`.
