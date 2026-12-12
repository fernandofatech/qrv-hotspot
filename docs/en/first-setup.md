---
title: First setup
description: Password, callsign, DMR ID, frequency, modem and network in the QRV web panel.
---

# First setup

Open `http://<ip-of-the-pi>/`. The panel works on a phone, a tablet and a computer.

## 1. Set the admin password

The yellow banner asks for it. Until a password exists, anyone on your network can change the
hotspot. Reading (the live panel, history, map) never needs a login; changing anything does. The
browser remembers the login.

## 2. Station

**Menu → Station**:

| Field | What to put |
|---|---|
| Callsign | yours, e.g. `PU2TQF` |
| DMR ID | 7 digits from radioid.net |
| RX / TX frequency | the same for a simplex hat (e.g. 433.065 MHz); different for a duplex hat |
| Colour code | 1 is usual; your radio must match |
| Location, latitude, longitude | shown on BrandMeister and on the map (city level is enough) |
| Access | **Only my ID** (default) or open to anyone |

!!! warning "Frequency"
    Use a frequency allowed for hotspots in your country and away from repeaters and satellites.
    In Brazil, simplex hotspots usually sit between 433.000 and 434.000 MHz.

## 3. Modem

Imported from Pi-Star / WPSD when they were there. For a new hat the defaults fit an MMDVM_HS_Hat
on `/dev/ttyAMA0`. If the radio hears the hotspot but the hotspot does not hear the radio, adjust
**RX offset** (in Hz) until the BER on the meter drops below 1 %.

## 4. DMR network

**Menu → DMR**: pick the network from the list (every public Homebrew master is there), type the
hotspot password of that network and, for BrandMeister, the **SelfCare API key** if you want to
manage talkgroups from the panel. The ID can carry a hotspot suffix (`724546502` for the second
hotspot of `7245465`).

## 5. Other modes

Each mode is a card with a switch: D-Star, YSF, P25, NXDN, M17, POCSAG and APRS. Turn on what your
radios do; see [Modes](modes/index.md).

**Save and apply** writes every configuration file and restarts only what changed. If a file did
not change, nothing restarts.

## 6. Test

- DMR: private call to **9990** (BrandMeister parrot): you hear yourself back.
- YSF: room 00001 (parrot). P25 and NXDN: TG 10.
- **System → Diagnostics → TEST** checks the network, DNS, the masters and the reflectors.
