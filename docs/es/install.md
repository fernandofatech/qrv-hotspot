---
title: Instalación
description: Instala QRV Hotspot en una Raspberry Pi con un hat MMDVM, junto a Pi-Star, WPSD o Raspberry Pi OS.
---

# Instalación

QRV se instala **junto a** lo que hay en la tarjeta. Si ya usas Pi-Star o WPSD, no se borra nada
de ellos: cambias entre los dos con un comando.

## Qué necesitas

- Una Raspberry Pi (Zero 2 W o superior) con un hat MMDVM o un módem MMDVM por USB.
- **Raspberry Pi OS 32 bits** (Trixie o Bookworm), o una tarjeta que ya tenga Pi-Star / WPSD
  (también son de 32 bits). El sistema de 64 bits todavía no está soportado.
- La Pi en tu red (cable o Wi-Fi) y acceso por SSH.
- Tu indicativo y tu DMR ID de [radioid.net](https://radioid.net) (gratis).

## Instalación en una línea

Entra a la Pi por SSH y ejecuta:

```bash
curl -fsSL https://github.com/fernandofatech/qrv-hotspot/releases/latest/download/install-qrv.sh | sudo bash
```

El instalador:

1. descarga la última versión y verifica su SHA-256;
2. instala con `apt` las bibliotecas que necesita (`mosquitto`, `libmosquitto1`, `libsamplerate0`,
   `libcurl`, `stm32flash`);
3. copia los programas a `/opt/ce-pi`, las unidades systemd a `/etc/systemd/system` y el comando `qrv`
   a `/usr/local/bin`;
4. **importa tus ajustes actuales** si encuentra una configuración MMDVM (`/etc/mmdvmhost`,
   `/etc/dmrgateway` de Pi-Star o WPSD): indicativo, ID, frecuencias, módem, red y contraseña;
5. escribe la configuración de cada programa a partir de esos ajustes.

Todavía no se activa nada. Cuando estés listo:

```bash
sudo qrv on
```

Luego abre `http://<ip-of-the-pi>/` en un navegador y sigue con [Primera configuración](first-setup.md).

!!! tip "Instalar y cambiar de una vez"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --on`

!!! tip "Una versión específica"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --version v1.0.0`

## Instalación manual

Desde un tarball de versión (`qrv-<version>-armhf.tar.gz`, en la
[página de versiones](https://github.com/fernandofatech/qrv-hotspot/releases)):

```bash
tar xzf qrv-*-armhf.tar.gz && cd qrv-*-armhf
sudo apt-get install -y mosquitto mosquitto-clients libmosquitto1 libsamplerate0 stm32flash
sudo bash image/install.sh bin share
sudo qrv on
```

## Desde el código fuente

`ce-pid` compila con Go 1.22+ y ninguna otra dependencia:

```bash
git clone https://github.com/fernandofatech/qrv-hotspot && cd qrv-hotspot/daemon
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

Los programas originales se compilan en una Pi con `bench/setup-bench.sh` (commits fijados) y el firmware
del módem con `bench/build-modem-fw.sh`. `bench/release.sh` pone todo en un tarball. Ver
[Contribuir](contributing.md).

## Desinstalar

```bash
sudo qrv off                       # old image back (if there was one)
sudo systemctl disable --now ce-pid ce-mmdvmhost ce-dmrgateway
sudo rm -rf /opt/ce-pi /etc/ce-pi /var/lib/ce-pi /usr/local/bin/qrv /etc/systemd/system/ce-*.service
sudo systemctl daemon-reload
```
