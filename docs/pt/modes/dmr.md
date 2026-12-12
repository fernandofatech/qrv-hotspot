---
title: DMR
description: Redes DMR, talkgroups, XLX e duplex no QRV.
---

# DMR

O DMR passa pelo **DMRGateway**. O QRV escolhe a rede na lista pública de masters Homebrew
(BrandMeister, TGIF, FreeDMR, ADN Systems, SystemX, DMR+ e outros), ou uma personalizada.

## Rede

**Menu → DMR**: rede, senha de hotspot, o ID nessa rede (seu ID DMR, ou com sufixo de dois dígitos
para um segundo hotspot), color code e, nas redes no estilo FreeDMR, o texto de **opções** (RPTO,
por exemplo `TS2=7242;SINGLE=1`).

## Talkgroups

- Transmita num talkgroup para conectar (dinâmico); chamada privada para **4000** derruba.
- Chamada privada para **9990** é o papagaio.
- No BrandMeister com a chave de API, veja [BrandMeister](../brandmeister.md).

## XLX pelo DMR

**Menu → DMR → XLX**: número do refletor, módulo e o talkgroup que o leva (6). Na linha de comando:
`xlx 493 e`. Troca de módulo por chamada privada para 64000 + módulo (A = 64001).

## Simplex e duplex

Um hat simplex usa só o slot 2. Com um Dual Hat, ligue **Duplex** (duas frequências) e os dois
slots passam a ser usados.

## Detalhes da chamada

O painel mostra o talker alias quando o rádio manda um; senão, o nome da base do RadioID (baixada
todo dia, cerca de 320 000 IDs). BER, perda e duração vão para o histórico.
