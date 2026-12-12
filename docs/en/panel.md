---
title: The radio panel
description: Front panel, LCD, keys, meters, map and the panes of the QRV web app.
---

# The radio panel

The **Radio** tab is a radio front panel that fits one screen: on a computer everything sits side by
side, on a phone in portrait it stacks with a keypad, in landscape it goes back to two columns.

![Radio panel on a computer](../img/web/radio-desktop.png){ loading=lazy }

<div class="grid" markdown>

![On a phone](../img/web/radio-phone.png){ loading=lazy }

![History](../img/web/history.png){ loading=lazy }

</div>

## LCD

Shows the mode, what you are linked to (talkgroup, reflector, room), the channel position in the
list and, during a call, who is talking: callsign, name, city, talkgroup, slot, duration and BER.
**VFO** or **MEM** on the left says whether the arrows walk the full list of the mode or your
[codeplug](codeplug.md).

On a touch screen, swipe the LCD sideways to change channel and up/down to change mode.

## Keys

| Key | Does |
|---|---|
| **V/M** | VFO ⇄ MEM |
| **ENT** | link the channel on the LCD |
| **MOD** | module letter (D-Star, XLX, M17) |
| **CW** | send the CW ID now |
| **LINK / UNLINK** | link / unlink; on DMR, UNLINK drops the dynamic talkgroups |
| **RST** | reset the modem (press twice): MMDVM-Host restarts and the modem reloads |
| **MAP** | the map full screen |
| **CMD** | the [command line](command-line.md) |

The LEDs above the LCD are the modes: lit = on, blinking = linking, red = network failed.

## Meters

- **RX**: signal of the radio that is transmitting to the hotspot now (S-units, IARU S9 = −93 dBm)
  and its bit error rate; between calls, the last RF call.
- **TX**: RF level and the estimated output power of the modem, with the frequencies.
- **Link**: Wi-Fi signal and SSID, or cable.
- **CPU**: temperature, load, free memory, uptime.

Which meters show, the density of the panel and the map are under **View** (++shift+v++).

## Map

Who you hear, placed at the centre of their state or country (never the exact address), with a line
to your station. It fits the area that has traffic.

## Panes

Under the panel: **Heard** (last heard, with filters), **BrandMeister** (the talkgroups of the
hotspot: static, dynamic, timed, with add/remove) and **Codeplug**.

## Other tabs

- **Log**: the history of every call, searchable, with duration, BER, loss and the network.
- **Menu**: all the settings, one card per mode.
- **System**: services, logs live, diagnostics, memories (profiles), backup, Wi-Fi, modem firmware,
  restart, reboot and power off.
