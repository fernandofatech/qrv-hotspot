---
title: Codeplug, VFO e memórias
description: Canais com nome em todos os modos, chamados num passo só, e memórias que trocam a configuração inteira.
---

# Codeplug, VFO e memórias

O QRV tem dois jeitos de guardar favoritos, como um rádio.

## Codeplug (canais)

Uma lista de canais com nome, cada um com um **modo** e um **destino**: um talkgroup DMR, um módulo
XLX, um refletor D-Star ou M17 com módulo, uma sala YSF, um talkgroup P25 ou NXDN. Chamar um canal
manda **um comando de link**: nada reinicia.

- **V/M** (ou ++v++) passa para **MEM**: as setas percorrem o codeplug em vez da lista inteira.
- Os dígitos pulam para um canal (++1++ … ++9++, dois dígitos de 10 em diante).
- **+ ATUAL** salva onde você está conectado agora; **+ NEW** abre um canal vazio.
- Até 250 canais. Importação e exportação em **CSV**: `name,mode,target`.

```csv
name,mode,target
BRASIL,DMR,724
SP,DMR,7242
PARROT,DMR,9990
XLX493E,XLX,493 E
BR-YSF,YSF,Brazil
REF001C,D-Star,REF001 C
M17-M17C,M17,M17-M17 C
```

Um primeiro codeplug é montado a partir dos seus ajustes (seus talkgroups estáticos, XLX, sala
inicial do YSF, refletor D-Star, talkgroups P25/NXDN, refletor M17).

## Memórias (perfis) { #memories-profiles }

Uma memória é uma foto de **todos** os ajustes: rede, frequência, modos. Chamar uma troca a
configuração e reinicia o que mudou. Use para "casa" e "portátil", ou uma memória por rede.
**Sistema → Memórias**, ou `mem 2` / `save NAME` na linha de comando.
