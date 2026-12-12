---
title: Atualização
description: Atualize o QRV Hotspot para a versão mais recente.
---

# Atualização

```bash
sudo qrv update            # latest release
sudo qrv update v1.2.0     # a given version
```

A atualização baixa a versão, confere o SHA-256, troca os programas e reinicia o QRV se ele estiver
ligado. Ajustes, memórias, codeplug e histórico são mantidos.

As listas de refletores, os nomes dos talkgroups do BrandMeister e a base de IDs DMR se atualizam
sozinhas todo dia (**Sistema → Atualizar listas** faz isso na hora).

O firmware do modem é separado: veja [Firmware do modem](modem-firmware.md).
