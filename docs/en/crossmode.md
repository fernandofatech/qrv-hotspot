---
title: Cross-mode C4FM to DMR
description: Talk on a Yaesu System Fusion radio and be heard on a BrandMeister talkgroup, and back, with no vocoder.
---

# Cross-mode C4FM ⇄ DMR

Both System Fusion (in the V/D mode 2, "DN") and DMR carry the same codec, **AMBE+2** at
2450 bit/s of speech. Only the forward error correction around it differs. QRV unwraps the voice
from one and wraps it in the other, frame by frame: **no vocoder, no transcoding, no quality
loss**, and it runs on a Zero 2 W with a few percent of CPU.

```mermaid
flowchart LR
  Y((Yaesu)) -- C4FM --> H[MMDVM-Host] --> YG[YSFGateway] -- room 00002 --> C[ce-pid<br/>cross-mode]
  C -- Homebrew --> BM[(BrandMeister<br/>TG 724)]
  BM --> C --> YG --> H --> Y
```

## Turn it on

**Menu → System Fusion → Cross-mode**:

1. Turn on YSF and DMR (BrandMeister).
2. Pick the **talkgroup** (e.g. 724).
3. The bridge logs in to BrandMeister as **an extra hotspot of yours**: your DMR ID with suffix 16
   (`724546516` for `7245465`). It uses the hotspot password of the DMR network.
4. With the API key, QRV makes the talkgroup **static** on that device by itself.

On the Yaesu, connect to room **00002** ("YSF2DMR") with Wires-X. What you say goes to the
talkgroup; what the talkgroup says comes to the radio with the callsign of who talks.

## Limits

- Only **DN** (V/D mode 2) voice: set the Yaesu to DN, not VW (full rate).
- One talkgroup at a time.
- The bridge appears on BrandMeister as a hotspot with software `20261212` and package
  `MMDVM_QRV` (BrandMeister requires both formats).
