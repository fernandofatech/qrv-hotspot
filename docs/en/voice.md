---
title: Voice announcements
description: The hotspot spells the callsign of the station that just talked, on your radio only.
---

# Voice announcements

When a network station ends a DMR call, the hotspot can **spell its callsign** to your radio, on
the same slot: "papa uniform two tango quebec foxtrot". It never goes to the network.

**Menu → Voice on the radio**:

| Option | |
|---|---|
| Say the callsign after each call | on / off |
| Voice | English (en_GB) or Portuguese (pt_PT) clips |
| Only after calls of at least | seconds (default 5): short kerchunks are skipped |
| Only favourites | only the callsigns in the favourites list (Notifications) |

How it works: `ce-pid` sits between MMDVM-Host and DMRGateway on the local link (ports
62034/62033 ⇄ 62032/62031), passes every packet unchanged and, after a call, plays a short DMR
voice stream built from the AMBE+2 clips that ship with DMRGateway. If someone else starts talking
in the next 1.5 s the announcement is skipped, and if a call starts during one it is cut.
