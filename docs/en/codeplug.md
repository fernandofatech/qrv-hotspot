---
title: Codeplug, VFO and memories
description: Named channels across every mode, recalled in one step, plus memories that swap the whole configuration.
---

# Codeplug, VFO and memories

QRV has two ways to keep favourites, like a radio.

## Codeplug (channels)

A list of named channels, each one a **mode** and a **target**: a DMR talkgroup, an XLX module, a
D-Star or M17 reflector with module, a YSF room, a P25 or NXDN talkgroup. Recalling a channel sends
**one link command**: nothing restarts.

- **V/M** (or ++v++) switches to **MEM**: the arrows walk the codeplug instead of the full list.
- Digits jump to a channel (++1++ … ++9++, two digits for 10 and up).
- **+ CURRENT** saves what you are linked to now; **+ NEW** opens an empty channel.
- Up to 250 channels. **CSV** import and export: `name,mode,target`.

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

A first codeplug is made from your settings (your static talkgroups, XLX, YSF start room, D-Star
reflector, P25/NXDN talkgroups, M17 reflector).

## Memories (profiles)

A memory is a snapshot of **all** the settings: network, frequency, modes. Recalling one swaps the
configuration and restarts what changed. Use them for "home" and "portable", or one memory per
network. **System → Memories**, or `mem 2` / `save NAME` on the command line.
