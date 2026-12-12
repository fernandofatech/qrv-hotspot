---
title: Arquivos e caminhos
description: Onde o QRV guarda programas, ajustes, dados e logs.
---

# Arquivos e caminhos

| Caminho | O que é |
|---|---|
| `/opt/ce-pi/bin/` | o `ce-pid` e os programas do upstream |
| `/opt/ce-pi/share/` | dados só de leitura: salas FCS, clipes de voz D-Star/M17/DMR, firmware do modem |
| `/etc/ce-pi/settings.json` | **os ajustes** (modo 600, com segredos dentro) |
| `/etc/ce-pi/*.ini` | configuração gerada de cada programa: não edite, eles são reescritos |
| `/etc/ce-pi/core.env` | qual build do MMDVM-Host roda |
| `/etc/ce-pi/previous-units.txt` | serviços da imagem antiga, enquanto o QRV está ligado |
| `/etc/ce-pi/auth` | hash da senha de administrador |
| `/var/lib/ce-pi/` | dados: histórico, listas de refletores, IDs DMR, codeplug, memórias, backups de firmware |
| `/var/log/qrv/` | logs diários `MMDVM-YYYY-MM-DD.log`, `DMRGateway-…`, `M17Gateway-…` (guardados por 7 dias) |
| `/etc/systemd/system/ce-*.service` | units |
| `/usr/local/bin/qrv` | o comando de alternar / atualizar |

Os logs diários mantêm os nomes que o MMDVM-Host usava, então as ferramentas que os acompanham
(Loki, coletores, dashboards) continuam funcionando.
