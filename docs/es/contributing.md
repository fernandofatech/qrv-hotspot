---
title: Contribuir
description: Cómo reportar problemas, traducir y enviar código a QRV Hotspot.
---

# Contribuir

Los issues y pull requests son bienvenidos:
[github.com/fernandofatech/qrv-hotspot](https://github.com/fernandofatech/qrv-hotspot).

## Reportar un problema

Abre un issue con: la versión de QRV (`qrv version`), la Pi y el módem (Sistema muestra ambos), qué
hiciste, qué esperabas y las líneas del log alrededor (Sistema → Logs → Descargar). Quita
contraseñas y claves antes de pegar.

## Traducir

Los textos del panel están en `daemon/cmd/ce-pid/web/i18n.js` (el inglés es la base, las claves que faltan vuelven
a él). Esta documentación está en `docs/<language>/`.

## Código

```bash
cd daemon
go test ./...
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

- Solo la biblioteca estándar de Go. Sin dependencias nuevas.
- **Escribe el código de protocolos a partir de la especificación.** No copies código de Pi-Star, WPSD, MMDVM_CM ni
  de otros proyectos cuya licencia no lo permita.
- Los programas originales quedan sin modificar. Si algo tiene que cambiar ahí, envíalo a G4KLX.
- Un banco de pruebas en una Pi: `bench/setup-bench.sh` (compilación de los originales), `bench/build-modem-fw.sh`
  (firmware del módem), `bench/deploy.sh <bench> <hotspot>` (despliegue), `bench/release.sh` (tarball).

## Documentación

```bash
pip install mkdocs-material mkdocs-static-i18n
mkdocs serve
```
