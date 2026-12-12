---
title: Como contribuir
description: Como relatar problemas, traduzir e mandar código para o QRV Hotspot.
---

# Como contribuir

Issues e pull requests são bem-vindos:
[github.com/fernandofatech/qrv-hotspot](https://github.com/fernandofatech/qrv-hotspot).

## Relatar um problema

Abra uma issue com: a versão do QRV (`qrv version`), o Pi e o modem (o Sistema mostra os dois), o
que você fez, o que esperava e as linhas do log em volta (Sistema → Registros → Download). Tire
senhas e chaves antes de colar.

## Traduzir

Os textos do painel ficam em `daemon/cmd/ce-pid/web/i18n.js` (o inglês é a base; chaves que faltam
caem nele). Esta documentação fica em `docs/<language>/`.

## Código

```bash
cd daemon
go test ./...
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o ce-pid ./cmd/ce-pid
```

- Só a biblioteca padrão do Go. Nada de dependências novas.
- **Escreva o código de protocolo a partir da especificação.** Não copie código do Pi-Star, do WPSD,
  do MMDVM_CM ou de outros projetos cuja licença não permita.
- Os programas do upstream ficam sem modificação. Se algo tiver de mudar lá, mande para o G4KLX.
- Uma bancada de testes num Pi: `bench/setup-bench.sh` (builds do upstream),
  `bench/build-modem-fw.sh` (firmware do modem), `bench/deploy.sh <bench> <hotspot>` (deploy),
  `bench/release.sh` (tarball).

## Documentação

```bash
pip install mkdocs-material mkdocs-static-i18n
mkdocs serve
```
