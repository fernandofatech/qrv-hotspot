---
title: Instalação
description: Instale o QRV Hotspot num Raspberry Pi com hat MMDVM, ao lado do Pi-Star, do WPSD ou do Raspberry Pi OS.
---

# Instalação

O QRV se instala **ao lado** do que já está no cartão. Se você já usa Pi-Star ou WPSD, nada deles é
removido: você alterna entre os dois com um comando.

## O que você precisa

- Um Raspberry Pi (Zero 2 W ou melhor) com hat MMDVM ou um modem MMDVM via USB.
- **Raspberry Pi OS 32 bits** (Trixie ou Bookworm), ou um cartão que já roda Pi-Star / WPSD
  (eles também são 32 bits). O sistema de 64 bits ainda não é suportado.
- O Pi na sua rede (cabo ou Wi-Fi) e acesso por SSH.
- Seu indicativo e seu ID DMR do [radioid.net](https://radioid.net) (gratuito).

## Instalação em uma linha

Entre no Pi por SSH e rode:

```bash
curl -fsSL https://github.com/fernandofatech/qrv-hotspot/releases/latest/download/install-qrv.sh | sudo bash
```

O instalador:

1. baixa a versão mais recente e confere o SHA-256;
2. instala com `apt` as bibliotecas de que precisa (`mosquitto`, `libmosquitto1`, `libsamplerate0`,
   `libcurl`, `stm32flash`);
3. copia os programas para `/opt/ce-pi`, as units do systemd para `/etc/systemd/system` e o comando
   `qrv` para `/usr/local/bin`;
4. **importa seus ajustes atuais** se encontrar uma configuração MMDVM (`/etc/mmdvmhost`,
   `/etc/dmrgateway` do Pi-Star ou do WPSD): indicativo, ID, frequências, modem, rede e senha;
5. escreve a configuração de cada programa a partir desses ajustes.

Nada é ativado ainda. Quando estiver pronto:

```bash
sudo qrv on
```

Depois abra `http://<ip-of-the-pi>/` no navegador e siga para a [Primeira configuração](first-setup.md).

!!! tip "Instalar e trocar de uma vez"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --on`

!!! tip "Uma versão específica"
    `curl -fsSL …/install-qrv.sh | sudo bash -s -- --version v1.0.0`

## Instalação manual

A partir de um tarball de release (`qrv-<version>-armhf.tar.gz`, na
[página de releases](https://github.com/fernandofatech/qrv-hotspot/releases)):

```bash
tar xzf qrv-*-armhf.tar.gz && cd qrv-*-armhf
sudo apt-get install -y mosquitto mosquitto-clients libmosquitto1 libsamplerate0 stm32flash
sudo bash image/install.sh bin share
sudo qrv on
```

## A partir do código-fonte

O `ce-pid` compila com Go 1.22+ e nenhuma outra dependência:

```bash
git clone https://github.com/fernandofatech/qrv-hotspot && cd qrv-hotspot/daemon
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

Os programas do upstream são compilados num Pi pelo `bench/setup-bench.sh` (commits fixados) e o
firmware do modem pelo `bench/build-modem-fw.sh`. O `bench/release.sh` junta tudo num tarball. Veja
[Como contribuir](contributing.md).

## Desinstalar

```bash
sudo qrv off                       # old image back (if there was one)
sudo systemctl disable --now ce-pid ce-mmdvmhost ce-dmrgateway
sudo rm -rf /opt/ce-pi /etc/ce-pi /var/lib/ce-pi /usr/local/bin/qrv /etc/systemd/system/ce-*.service
sudo systemctl daemon-reload
```
