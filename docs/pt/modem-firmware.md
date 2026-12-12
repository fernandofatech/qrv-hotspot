---
title: Firmware do modem
description: Faça backup e atualize o firmware MMDVM_HS do hat pelo navegador, inclusive o firmware com M17.
---

# Firmware do modem

O hat tem processador próprio (um STM32) rodando o firmware **MMDVM_HS** do CA6JAU. A maioria dos
hats foi vendida com a **v1.5.2 (2020)**, que não tem M17. O QRV traz imagens mais novas
compiladas do código oficial e grava pelo navegador.

**Sistema → Firmware do modem** mostra:

- o firmware que o modem informa agora (placa, versão, cristal);
- se ele faz M17;
- as imagens que servem para este modem (**FLASH** em verde) e as outras.

## Atualizar

1. Aperte **FLASH** na imagem da sua placa e digite `FLASH` para confirmar.
2. O QRV para o rádio, põe o STM32 no bootloader da ROM (GPIO 20 = BOOT0 em nível alto, pulso no
   GPIO 21 = RESET), **salva o firmware atual** em `/var/lib/ce-pi/firmware-backup-*.bin`, grava e
   confere o novo e liga o rádio de novo.
3. O log mostra cada passo. Leva cerca de um minuto.

!!! success "Não tem como inutilizar o hat"
    O bootloader do STM32 fica na ROM e não pode ser apagado. Se uma gravação falhar (queda de
    energia, imagem errada), grave de novo. As imagens v1.5.2 também estão na lista, para voltar.

!!! warning "Placa e cristal"
    Use a imagem da sua placa (**MMDVM_HS_Hat** simplex ou **Dual Hat** duplex) e do seu cristal
    (**14.7456** ou **12.288 MHz**, está na descrição atual). O cristal errado deixa o modem fora de
    frequência até você gravar a imagem certa.

## Quais imagens

| Arquivo | Placa | Cristal | M17 |
|---|---|---|---|
| `mmdvm_hs_hat_fw.bin` | MMDVM_HS_Hat | 14.7456 MHz | sim |
| `mmdvm_hs_hat_fw-12mhz.bin` | MMDVM_HS_Hat | 12.288 MHz | sim |
| `mmdvm_hs_dual_hat_fw.bin` | MMDVM_HS_Dual_Hat | 14.7456 MHz | sim |
| `mmdvm_hs_dual_hat_fw-12mhz.bin` | MMDVM_HS_Dual_Hat | 12.288 MHz | sim |
| `v1.5.2-*.bin` | as mesmas | | não (para voltar) |

Só hats GPIO na UART do Pi são gravados pelo painel. Modems USB (ZUMspot USB, Nano DV USB) usam a
ferramenta do fabricante.

## Pelo terminal

```bash
sudo systemctl stop ce-mmdvmhost
sudo pinctrl set 20 op dh; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo stm32flash -r backup.bin /dev/ttyAMA0
sudo stm32flash -v -w /opt/ce-pi/share/firmware/mmdvm_hs_hat_fw.bin -g 0x0 /dev/ttyAMA0
sudo pinctrl set 20 op dl; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo systemctl start ce-mmdvmhost
```
