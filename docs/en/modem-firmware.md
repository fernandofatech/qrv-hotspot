---
title: Modem firmware
description: Back up and update the MMDVM_HS firmware of the hat from the browser, including the M17 firmware.
---

# Modem firmware

The hat has its own processor (an STM32) running the **MMDVM_HS** firmware by CA6JAU. Most hats
were sold with **v1.5.2 (2020)**, which has no M17. QRV ships newer images built from the official
source and writes them from the browser.

**System → Modem firmware** shows:

- the firmware the modem reports now (board, version, crystal);
- whether it can do M17;
- the images that fit this modem (**FLASH** in green) and the others.

## Update

1. Press **FLASH** on the image for your board and type `FLASH` to confirm.
2. QRV stops the radio, puts the STM32 in its ROM bootloader (GPIO 20 = BOOT0 high, pulse on
   GPIO 21 = RESET), **saves the current firmware** to `/var/lib/ce-pi/firmware-backup-*.bin`,
   writes and verifies the new one, and starts the radio again.
3. The log shows every step. It takes about a minute.

!!! success "It cannot brick the hat"
    The STM32 bootloader lives in ROM and cannot be erased. If a write fails (power cut, wrong
    image), flash again. The v1.5.2 images are in the list too, to go back.

!!! warning "Board and crystal"
    Use the image of your board (**MMDVM_HS_Hat** simplex or **Dual Hat** duplex) and crystal
    (**14.7456** or **12.288 MHz**, it is in the current description). The wrong crystal leaves the
    modem off frequency until you write the right image.

## Which images

| File | Board | Crystal | M17 |
|---|---|---|---|
| `mmdvm_hs_hat_fw.bin` | MMDVM_HS_Hat | 14.7456 MHz | yes |
| `mmdvm_hs_hat_fw-12mhz.bin` | MMDVM_HS_Hat | 12.288 MHz | yes |
| `mmdvm_hs_dual_hat_fw.bin` | MMDVM_HS_Dual_Hat | 14.7456 MHz | yes |
| `mmdvm_hs_dual_hat_fw-12mhz.bin` | MMDVM_HS_Dual_Hat | 12.288 MHz | yes |
| `v1.5.2-*.bin` | the same | | no (to go back) |

Only GPIO hats on the Pi UART are flashed from the panel. USB modems (ZUMspot USB, Nano DV USB) use
the maker's tool.

## From the shell

```bash
sudo systemctl stop ce-mmdvmhost
sudo pinctrl set 20 op dh; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo stm32flash -r backup.bin /dev/ttyAMA0
sudo stm32flash -v -w /opt/ce-pi/share/firmware/mmdvm_hs_hat_fw.bin -g 0x0 /dev/ttyAMA0
sudo pinctrl set 20 op dl; sudo pinctrl set 21 op dl; sleep 0.1; sudo pinctrl set 21 op dh
sudo systemctl start ce-mmdvmhost
```
