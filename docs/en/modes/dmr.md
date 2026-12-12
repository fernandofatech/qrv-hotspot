---
title: DMR
description: DMR networks, talkgroups, XLX and duplex in QRV.
---

# DMR

DMR goes through **DMRGateway**. QRV picks the network from the public list of Homebrew masters
(BrandMeister, TGIF, FreeDMR, ADN Systems, SystemX, DMR+ and others), or a custom one.

## Network

**Menu → DMR**: network, hotspot password, the ID on that network (your DMR ID, or with a two-digit
suffix for a second hotspot), colour code and, for FreeDMR-style networks, the **options** string
(RPTO, e.g. `TS2=7242;SINGLE=1`).

## Talkgroups

- Key up on a talkgroup to link it (dynamic); private call **4000** drops.
- Private call **9990** is the parrot.
- On BrandMeister with the API key, see [BrandMeister](../brandmeister.md).

## XLX over DMR

**Menu → DMR → XLX**: reflector number, module and the talkgroup that carries it (6). On the
command line: `xlx 493 e`. Module change by private call 64000 + module (A = 64001).

## Simplex and duplex

A simplex hat uses slot 2 only. With a Dual Hat turn on **Duplex** (two frequencies) and both slots
are used.

## Call details

The panel shows the talker alias when the radio sends one, otherwise the name from the RadioID
database (downloaded daily, about 320 000 IDs). BER, loss and the duration go to the history.
