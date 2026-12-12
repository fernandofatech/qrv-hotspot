---
title: Primeira configuração
description: Senha, indicativo, ID DMR, frequência, modem e rede no painel web do QRV.
---

# Primeira configuração

Abra `http://<ip-of-the-pi>/`. O painel funciona no celular, no tablet e no computador.

## 1. Defina a senha de administrador

A faixa amarela pede a senha. Enquanto não houver senha, qualquer um na sua rede pode mudar o
hotspot. Para ler (o painel ao vivo, o histórico, o mapa) nunca é preciso login; para mudar
qualquer coisa, é. O navegador lembra o login.

## 2. Estação

**Menu → Estação**:

| Campo | O que pôr |
|---|---|
| Indicativo | o seu, por exemplo `PU2TQF` |
| ID DMR | 7 dígitos do radioid.net |
| Frequência RX / TX | a mesma num hat simplex (por exemplo 433.065 MHz); diferentes num hat duplex |
| Color code | 1 é o comum; o seu rádio tem de usar o mesmo |
| Localização, latitude, longitude | aparece no BrandMeister e no mapa (o nível de cidade basta) |
| Acesso | **Só o meu ID** (padrão) ou aberto a qualquer um |

!!! warning "Frequência"
    Use uma frequência permitida para hotspots no seu país, longe de repetidoras e satélites.
    No Brasil, hotspots simplex costumam ficar entre 433.000 e 434.000 MHz.

## 3. Modem

Importado do Pi-Star / WPSD quando eles estavam lá. Num hat novo, os padrões servem para um
MMDVM_HS_Hat em `/dev/ttyAMA0`. Se o rádio ouve o hotspot mas o hotspot não ouve o rádio, ajuste o
**RX offset** (em Hz) até o BER no medidor cair abaixo de 1 %.

## 4. Rede DMR

**Menu → DMR**: escolha a rede na lista (todo master Homebrew público está lá), digite a senha de
hotspot dessa rede e, no BrandMeister, a **chave de API do SelfCare** se quiser gerenciar os
talkgroups pelo painel. O ID pode levar um sufixo de hotspot (`724546502` para o segundo hotspot de
`7245465`).

## 5. Outros modos

Cada modo é um cartão com uma chave: D-Star, YSF, P25, NXDN, M17, POCSAG e APRS. Ligue o que os
seus rádios fazem; veja [Modos](modes/index.md).

**Salvar e aplicar** escreve todos os arquivos de configuração e reinicia só o que mudou. Se um
arquivo não mudou, nada reinicia.

## 6. Teste

- DMR: chamada privada para **9990** (papagaio do BrandMeister): você ouve a própria voz de volta.
- YSF: sala 00001 (papagaio). P25 e NXDN: TG 10.
- **Sistema → Diagnóstico → TEST** confere a rede, o DNS, os masters e os refletores.
