---
title: Solução de problemas
description: Problemas comuns do QRV Hotspot e como resolver.
---

# Solução de problemas

Comece por **Sistema → Diagnóstico → TEST** e **Sistema → Registros** (filtre por programa ou
texto). Pelo SSH: `qrv status`, `journalctl -u ce-pid -u ce-mmdvmhost -f`, `tail -f
/var/log/qrv/MMDVM-$(date -u +%F).log`.

## O painel diz "modem sem resposta"

- Outro programa está segurando a porta serial: `qrv status` (a imagem antiga tem de estar parada;
  o `sudo qrv on` para ela).
- Porta errada: os hats usam `/dev/ttyAMA0`; com o Bluetooth ligado, o Pi 3/4/Zero 2 W precisa de
  `dtoverlay=miniuart-bt` (ou `disable-bt`) em `/boot/firmware/config.txt`.
- **RST** reinicia o modem; depois de uma atualização de firmware, espere 10 s.

## O rádio ouve o hotspot, o hotspot não ouve o rádio

Desvio de frequência. Transmita e olhe o BER no medidor de RX; ajuste **Menu → Modem → RX offset**
em passos de 100 Hz até o BER ficar abaixo de 1 %.

## Rede DMR com "falha"

- Senha de hotspot errada (BrandMeister: SelfCare → hotspot security).
- O ID com sufixo não é seu, ou outro hotspot está usando.
- No BrandMeister, `MSTNAK` logo depois do login quer dizer que o master recusou a configuração.

## YSF / P25 / NXDN não sobem

Eles precisam do seu ID DMR em **Menu → Estação**. O NXDN precisa de um ID NXDN gravado no rádio.

## O M17 não liga

"The modem firmware v1.5.2 has no M17": atualize em **Sistema → Firmware do modem**.

## O painel fica lento num Zero W

O primeiro Zero W (um núcleo só) funciona, mas o mapa e os painéis pesam. Use **Visualização →
Densidade** compacta e feche o mapa.

## Voltar para o Pi-Star / WPSD

`sudo qrv off`. Nada deles foi alterado.
