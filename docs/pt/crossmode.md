---
title: Cross-mode C4FM para DMR
description: Fale num rádio Yaesu System Fusion e seja ouvido num talkgroup do BrandMeister, e vice-versa, sem vocoder.
---

# Cross-mode C4FM ⇄ DMR

O System Fusion (no modo V/D 2, "DN") e o DMR levam o mesmo codec, **AMBE+2** a 2450 bit/s de voz.
Só muda a correção de erros em volta dele. O QRV tira a voz de um e embrulha no outro, quadro a
quadro: **sem vocoder, sem transcodificação, sem perda de qualidade**, e roda num Zero 2 W com
poucos por cento de CPU.

```mermaid
flowchart LR
  Y((Yaesu)) -- C4FM --> H[MMDVM-Host] --> YG[YSFGateway] -- sala 00002 --> C[ce-pid<br/>cross-mode]
  C -- Homebrew --> BM[(BrandMeister<br/>TG 724)]
  BM --> C --> YG --> H --> Y
```

## Como ligar

**Menu → System Fusion → Cross-mode**:

1. Ligue o YSF e o DMR (BrandMeister).
2. Escolha o **talkgroup** (por exemplo 724).
3. A ponte entra no BrandMeister como **mais um hotspot seu**: seu ID DMR com sufixo 16
   (`724546516` para `7245465`). Ela usa a senha de hotspot da rede DMR.
4. Com a chave de API, o QRV deixa o talkgroup **estático** nesse aparelho sozinho.

No Yaesu, conecte na sala **00002** ("YSF2DMR") pelo Wires-X. O que você fala vai para o
talkgroup; o que o talkgroup fala chega ao rádio com o indicativo de quem está falando.

## Limites

- Só voz em **DN** (modo V/D 2): ponha o Yaesu em DN, não em VW (taxa cheia).
- Um talkgroup por vez.
- A ponte aparece no BrandMeister como um hotspot com software `20261212` e pacote `MMDVM_QRV`
  (o BrandMeister exige os dois formatos).
