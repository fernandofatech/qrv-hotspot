---
title: Contributing
description: How to report problems, translate and send code to QRV Hotspot.
---

# Contributing

Issues and pull requests are welcome:
[github.com/fernandofatech/qrv-hotspot](https://github.com/fernandofatech/qrv-hotspot).

## Report a problem

Open an issue with: the QRV version (`qrv version`), the Pi and the modem (System shows both), what
you did, what you expected, and the log lines around it (System → Logs → Download). Remove
passwords and keys before you paste.

## Translate

The panel texts are in `daemon/cmd/ce-pid/web/i18n.js` (English is the base, missing keys fall back
to it). These docs are in `docs/<language>/`.

## Code

```bash
cd daemon
go test ./...
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

- Go standard library only. No new dependencies.
- **Write protocol code from the specification.** Do not copy code from Pi-Star, WPSD, MMDVM_CM or
  other projects whose license does not allow it.
- Upstream programs stay unmodified. If something must change there, send it to G4KLX.
- A test bench on a Pi: `bench/setup-bench.sh` (upstream builds), `bench/build-modem-fw.sh`
  (modem firmware), `bench/deploy.sh <bench> <hotspot>` (deploy), `bench/release.sh` (tarball).

## Docs

```bash
pip install mkdocs-material mkdocs-static-i18n
mkdocs serve
```
