---
title: D-Star
description: Refletores D-Star e ircDDB no QRV.
---

# D-Star

O D-Star passa pelo **DStarGateway** (G4KLX). Refletores REF (DPlus), XRF (DExtra), DCS e XLX,
mais o roteamento de indicativos pelo **ircDDB**.

**Menu → D-Star**: módulo do hotspot (**B** é o comum em 70 cm), o refletor conectado ao ligar
(`REF001 C`, `XLX307 B`, `DCS002 S`) e ircDDB ligado/desligado.

## Pelo rádio

Os comandos de UR de sempre funcionam: `REF001CL` conecta, `       U` desconecta, `       I` pede
o status, `       E` é o teste de eco.

## Pelo painel

`dcs001 c` ou `ref001 c` na linha de comando, ou percorra a lista do D-Star no LCD com a letra do
módulo escolhida no **MOD**.

Indicativos com mais de 7 caracteres não podem usar D-Star (o campo do protocolo tem 8 caracteres
com o módulo).
