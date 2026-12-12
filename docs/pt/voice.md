---
title: Anúncio por voz
description: O hotspot soletra o indicativo da estação que acabou de falar, só no seu rádio.
---

# Anúncio por voz

Quando uma estação da rede termina um câmbio em DMR, o hotspot pode **soletrar o indicativo** dela
no seu rádio, no mesmo slot: "papa uniform two tango quebec foxtrot". Isso nunca vai para a rede.

**Menu → Voz no rádio**:

| Opção | |
|---|---|
| Falar o indicativo após cada câmbio | ligado / desligado |
| Voz | clipes em inglês (en_GB) ou português (pt_PT) |
| Só após câmbios de pelo menos | segundos (padrão 5): kerchunks curtos são ignorados |
| Só favoritos | só os indicativos da lista de favoritos (Notificações) |

Como funciona: o `ce-pid` fica entre o MMDVM-Host e o DMRGateway no link local (portas
62034/62033 ⇄ 62032/62031), repassa cada pacote sem mudança e, depois de um câmbio, toca um fluxo
curto de voz DMR montado com os clipes AMBE+2 que vêm com o DMRGateway. Se outra pessoa começar a
falar nos 1,5 s seguintes, o anúncio é pulado, e se uma chamada começar durante um anúncio, ele é
cortado.
