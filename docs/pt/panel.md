---
title: O painel de rádio
description: Painel frontal, LCD, teclas, medidores, mapa e os painéis do app web do QRV.
---

# O painel de rádio

A aba **Rádio** é o painel frontal de um rádio que cabe numa tela só: no computador fica tudo lado
a lado, no celular em pé vira uma coluna com teclado, deitado volta às duas colunas.

![Painel de rádio num computador](../img/web/radio-desktop.png){ loading=lazy }

<div class="grid" markdown>

![No celular](../img/web/radio-phone.png){ loading=lazy }

![Histórico](../img/web/history.png){ loading=lazy }

</div>

## LCD

Mostra o modo, onde você está conectado (talkgroup, refletor, sala), a posição do canal na lista e,
durante uma chamada, quem está falando: indicativo, nome, cidade, talkgroup, slot, duração e BER.
**VFO** ou **MEM** à esquerda diz se as setas percorrem a lista inteira do modo ou o seu
[codeplug](codeplug.md).

Numa tela de toque, arraste o LCD para o lado para trocar de canal e para cima/baixo para trocar
de modo.

## Teclas

| Tecla | Faz |
|---|---|
| **V/M** | VFO ⇄ MEM |
| **ENT** | conecta o canal que está no LCD |
| **MOD** | letra do módulo (D-Star, XLX, M17) |
| **CW** | manda a identificação em CW agora |
| **LINK / UNLINK** | conecta / desconecta; no DMR, UNLINK derruba os talkgroups dinâmicos |
| **RST** | reinicia o modem (aperte duas vezes): o MMDVM-Host reinicia e o modem recarrega |
| **MAP** | o mapa em tela cheia |
| **CMD** | a [linha de comando](command-line.md) |

Os LEDs acima do LCD são os modos: aceso = ligado, piscando = conectando, vermelho = falha na rede.

## Medidores

- **RX**: sinal do rádio que está transmitindo para o hotspot agora (unidades S, IARU S9 = −93 dBm)
  e a taxa de erro de bits; entre chamadas, a última chamada por RF.
- **TX**: nível de RF e a potência de saída estimada do modem, com as frequências.
- **Link**: sinal e SSID do Wi-Fi, ou cabo.
- **CPU**: temperatura, carga, memória livre, tempo ligado.

Quais medidores aparecem, a densidade do painel e o mapa ficam em **Visualização** (++shift+v++).

## Mapa

Quem você ouve, posicionado no centro do estado ou do país (nunca o endereço exato), com uma linha
até a sua estação. O mapa se ajusta à área que tem tráfego.

## Painéis

Abaixo do painel: **Ouvidos** (últimos ouvidos, com filtros), **BrandMeister** (os talkgroups do
hotspot: estáticos, dinâmicos, temporizados, com adicionar/remover) e **Codeplug**.

## Outras abas

- **Histórico**: todas as chamadas, com busca, duração, BER, perda e a rede.
- **Menu**: todos os ajustes, um cartão por modo.
- **Sistema**: serviços, logs ao vivo, diagnóstico, memórias (perfis), backup, Wi-Fi, firmware do
  modem, reiniciar serviços, reiniciar o Pi e desligar.
