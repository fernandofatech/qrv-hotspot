---
title: System Fusion (YSF)
description: Salas YSF e FCS, Wires-X e a ponte C4FM para DMR.
---

# System Fusion (YSF)

O C4FM passa pelo **YSFGateway**: todas as salas YSF da lista pública e as salas FCS.

**Menu → System Fusion**: a sala ao ligar (`Brazil`, `00460`, `FCS00290`), voltar para ela depois
de inatividade (revert, em minutos) e passthrough do Wires-X.

## Pelo rádio

Aperte **Wires-X** (DX) no Yaesu: a lista de salas vem do hotspot, e dá para buscar por nome. A
sala **00001** é o papagaio. A sala **00002** é a [ponte C4FM ⇄ DMR](../crossmode.md) quando ela
está ligada.

## Pelo painel

`ysf brazil`, `ysf 00460` ou `fcs00290` na linha de comando.
