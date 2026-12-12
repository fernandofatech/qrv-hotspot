---
title: BrandMeister talkgroups and automation
description: Static and dynamic talkgroups, schedules, one talkgroup at a time and idle drop with the SelfCare API key.
---

# BrandMeister talkgroups and automation

With the **SelfCare API key** of your BrandMeister account (BrandMeister → SelfCare → Profile → API
keys), QRV manages the talkgroups of the hotspot without the BrandMeister site.

!!! warning "The key is a password"
    It gives control of every device of your account. QRV stores it in `settings.json` (mode 600)
    and never shows it back: the field stays empty and "unchanged" keeps the stored one. If you ever
    paste it somewhere public, revoke it on BrandMeister and make a new one.

## Talkgroups pane

The **BrandMeister** pane lists the static, dynamic and timed talkgroups of the hotspot, with
their names. Add or remove a static one, or drop the dynamic ones. On the command line: `+724`,
`-724`, `drop`.

## Automation (Menu → BrandMeister)

- **Schedule**: keep a static talkgroup during a weekly window, e.g. TG 7242 on weekdays from 07:00
  to 09:30. Windows can cross midnight.
- **One talkgroup at a time**: the talkgroup you key up becomes the only static one. Good for a
  simplex hotspot on one slot.
- **Idle drop**: drop the dynamic talkgroups after N minutes with no traffic.

## Without the key

Linking still works the radio way: key up on a talkgroup to make it dynamic, private call 4000 to
drop, or type the talkgroup on the panel (it sends the same over the air to the master).
