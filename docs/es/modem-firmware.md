---
title: Firmware del módem
description: Respalda y actualiza desde el navegador el firmware MMDVM_HS del hat, incluido el firmware con M17.
---

# Firmware del módem

El hat tiene su propio procesador (un STM32) que corre el firmware **MMDVM_HS** de CA6JAU. La mayoría de los hats
se vendieron con **v1.5.2 (2020)**, que no tiene M17. QRV trae imágenes más nuevas compiladas desde el código
oficial y las graba desde el navegador.

**Sistema → Firmware del módem** muestra:

- el firmware que el módem informa ahora (placa, versión, cristal);
- si puede hacer M17;
- las imágenes que sirven para este módem (**FLASH** en verde) y las demás.

## Actualizar

1. Pulsa **FLASH** en la imagen de tu placa y escribe `FLASH` para confirmar.
2. QRV detiene la radio, pone el STM32 en su bootloader de ROM (GPIO 20 = BOOT0 en alto, pulso en
   GPIO 21 = RESET), **guarda el firmware actual** en `/var/lib/ce-pi/firmware-backup-*.bin`,
   graba y verifica el nuevo, y vuelve a arrancar la radio.
3. El log muestra cada paso. Tarda cerca de un minuto.

!!! success "No puede inutilizar el hat"
    El bootloader del STM32 vive en ROM y no se puede borrar. Si una grabación falla (corte de luz, imagen
    equivocada), graba de nuevo. Las imágenes v1.5.2 también están en la lista, para volver atrás.

!!! warning "Placa y cristal"
    Usa la imagen de tu placa (**MMDVM_HS_Hat** símplex o **Dual Hat** dúplex) y de tu cristal
    (**14.7456** o **12.288 MHz**, aparece en la descripción actual). El cristal equivocado deja el
    módem fuera de frecuencia hasta que grabes la imagen correcta.

## Qué imágenes

| Archivo | Placa | Cristal | M17 |
|---|---|---|---|
| `mmdvm_hs_hat_fw.bin` | MMDVM_HS_Hat | 14.7456 MHz | sí |
| `mmdvm_hs_hat_fw-12mhz.bin` | MMDVM_HS_Hat | 12.288 MHz | sí |
| `mmdvm_hs_dual_hat_fw.bin` | MMDVM_HS_Dual_Hat | 14.7456 MHz | sí |
| `mmdvm_hs_dual_hat_fw-12mhz.bin` | MMDVM_HS_Dual_Hat | 12.288 MHz | sí |
| `v1.5.2-*.bin` | las mismas | | no (para volver atrás) |

Desde el panel solo se graban los hats GPIO en el UART de la Pi. Los módems USB (ZUMspot USB, Nano DV USB) usan
la herramienta del fabricante.

## Desde la terminal

```bash
sudo systemctl stop ce-mmdvmhost
sudo pinctrl set 20 op dh; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo stm32flash -r backup.bin /dev/ttyAMA0
sudo stm32flash -v -w /opt/ce-pi/share/firmware/mmdvm_hs_hat_fw.bin -g 0x0 /dev/ttyAMA0
sudo pinctrl set 20 op dl; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo systemctl start ce-mmdvmhost
```
