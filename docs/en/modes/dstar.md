---
title: D-Star
description: D-Star reflectors and ircDDB in QRV.
---

# D-Star

D-Star goes through **DStarGateway** (G4KLX). REF (DPlus), XRF (DExtra), DCS and XLX reflectors,
plus **ircDDB** callsign routing.

**Menu → D-Star**: module of the hotspot (**B** is usual on 70 cm), the reflector linked at start
(`REF001 C`, `XLX307 B`, `DCS002 S`) and ircDDB on/off.

## From the radio

The usual UR commands work: `REF001CL` links, `       U` unlinks, `       I` asks the status,
`       E` is the echo test.

## From the panel

`dcs001 c` or `ref001 c` on the command line, or walk the D-Star list on the LCD with the module
letter set by **MOD**.

Callsigns over 7 characters cannot use D-Star (the protocol field is 8 characters with the module).
