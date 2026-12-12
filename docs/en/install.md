---
title: Install
description: Install QRV Hotspot on a Raspberry Pi with an MMDVM hat, next to Pi-Star, WPSD or Raspberry Pi OS.
---

# Install

QRV installs **next to** what is on the card. If you already run Pi-Star or WPSD, nothing of theirs
is removed: you switch between the two with one command.

## What you need

- A Raspberry Pi (Zero 2 W or better) with an MMDVM hat or a USB MMDVM modem.
- **Raspberry Pi OS 32-bit** (Trixie or Bookworm), or a card that already runs Pi-Star / WPSD
  (they are 32-bit too). The 64-bit OS is not supported yet.
- The Pi on your network (cable or Wi-Fi) and SSH access.
- Your callsign and your DMR ID from [radioid.net](https://radioid.net) (free).

## One-line install

Log in to the Pi over SSH and run:

```bash
curl -fsSL https://github.com/fernandofatech/qrv-hotspot/releases/latest/download/install-qrv.sh | sudo bash
```

The installer:

1. downloads the latest release and checks its SHA-256;
2. installs the runtime libraries it needs (`mosquitto`, `libmosquitto1`, `libsamplerate0`,
   `libcurl`, `stm32flash`) with `apt`;
3. copies the programs to `/opt/ce-pi`, the systemd units to `/etc/systemd/system` and the `qrv`
   command to `/usr/local/bin`;
4. **imports your current settings** if it finds an MMDVM configuration (`/etc/mmdvmhost`,
   `/etc/dmrgateway` from Pi-Star or WPSD): callsign, ID, frequencies, modem, network and password;
5. writes the configuration of every program from those settings.

Nothing is switched on yet. When you are ready:

```bash
sudo qrv on
```

Then open `http://<ip-of-the-pi>/` in a browser and continue with [First setup](first-setup.md).

!!! tip "Install and switch at once"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --on`

!!! tip "A specific version"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --version v1.0.0`

## Manual install

From a release tarball (`qrv-<version>-armhf.tar.gz`, on the
[releases page](https://github.com/fernandofatech/qrv-hotspot/releases)):

```bash
tar xzf qrv-*-armhf.tar.gz && cd qrv-*-armhf
sudo apt-get install -y mosquitto mosquitto-clients libmosquitto1 libsamplerate0 stm32flash
sudo bash image/install.sh bin share
sudo qrv on
```

## From source

`ce-pid` builds with Go 1.22+ and no other dependency:

```bash
git clone https://github.com/fernandofatech/qrv-hotspot && cd qrv-hotspot/daemon
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

The upstream programs are built on a Pi by `bench/setup-bench.sh` (pinned commits) and the modem
firmware by `bench/build-modem-fw.sh`. `bench/release.sh` puts everything in a tarball. See
[Contributing](contributing.md).

## Uninstall

```bash
sudo qrv off                       # old image back (if there was one)
sudo systemctl disable --now ce-pid ce-mmdvmhost ce-dmrgateway
sudo rm -rf /opt/ce-pi /etc/ce-pi /var/lib/ce-pi /usr/local/bin/qrv /etc/systemd/system/ce-*.service
sudo systemctl daemon-reload
```
