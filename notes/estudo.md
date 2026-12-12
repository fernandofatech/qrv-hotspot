# Estudo: hotspot CE para Raspberry Pi

Levantamento feito em 12/12/2026 para decidir como refazer, em código aberto, o software do hotspot que
hoje roda Pi-Star/WPSD num Raspberry Pi, juntando o que já foi feito no ESP32 MMDVM Hotspot CE.

Nome de trabalho: **Hotspot CE Pi** (repositório `hotspot-ce-pi`). Dá para trocar antes de abrir.

## 1. O aparelho de hoje

| Item | O que tem |
|---|---|
| Placa | Raspberry Pi Zero 2 W Rev 1.0, 4× Cortex-A53, 463 MB de RAM livres para o sistema |
| Sistema | Raspbian 13 (Trixie), kernel 6.12, 32 bits |
| Software | WPSD (build 20261201), MMDVMHost da WPSD, DMRGateway, APRSGateway, watchdog |
| Modem | MMDVM_HS_Hat v1.5.2, ADF7021, firmware CA6JAU, `/dev/ttyAMA0`, simplex 433,065 MHz |
| Visor | OLED SSD1306 128×64 no I2C (endereço 0x3C), dirigido pelo próprio MMDVMHost (`Display=OLED`, `Type=3`) |
| Modos ligados | Só DMR, BrandMeister 7242 (SystemX cadastrado e desligado) |
| Rede | Cabo USB (DM9601) em .242, Wi-Fi reserva em .241 |
| Uso | 213 MB de RAM em uso, 2,4 GB de 29 GB no cartão |

Bancada disponível sem mexer no hotspot de uso: o **Raspberry Pi 3 B+** (.65, Trixie, 920 MB, placa
MMDVM duplex, `mmdvmhost` parado). Ele roda o vigia, então os testes lá convivem com ele.

## 2. O que mudou lá fora (e muda o desenho)

1. **O MMDVMHost oficial (G4KLX, agora `g4klx/MMDVM-Host`) não tem mais código de visor.** O estado
   sai por **MQTT com JSON** (tópico `<nome>/json`, schema publicado no repositório) e os comandos
   entram por MQTT (`<nome>/command`: `mode dmr`, `enable ysf`, `cw`, `reload`, `status`...). O visor
   virou outro programa (MMDVM-Display). A porta UDP antiga de comandos remotos sumiu.
   Ou seja: **um daemon nosso ouvindo o MQTT é exatamente a arquitetura que o upstream espera.**
2. **O M17 saiu das ferramentas do G4KLX** (julho de 2025). Continua no fork do M17 Project
   (`M17-Project/MMDVMHost`, GPL-2.0) e em bibliotecas como `jancona/m17` (Go, Apache-2.0).
3. **A WPSD virou duas coisas:** a "Classic" e a **Palisade**, fechada e paga por aparelho, cujos termos
   proíbem reaproveitar código, desenho, textos e imagens. Nome e logo são marca do autor.
4. **O painel do Pi-Star não tem licença** nenhuma no GitHub: juridicamente é "todos os direitos
   reservados". Os scripts também.

## 3. Licenças: o que pode e o que não pode

| Peça | Licença | Uso no projeto |
|---|---|---|
| MMDVM-Host, DMRGateway, YSF/P25/NXDN/DAPNET/APRS/FM/DStar gateways, MMDVMCal, MMDVM-Display, MMDVM-Info | GPL-2.0 | Usar como estão, em processos separados, compilados de versão fixa. Ao distribuir imagem, publicar o fonte deles |
| Firmware MMDVM_HS (CA6JAU) | GPL-2.0 | Atualizar o modem pela interface, como hoje |
| Fork M17 do MMDVMHost | GPL-2.0 | Fonte do modo M17 |
| `jancona/m17` | Apache-2.0 | Opção para M17 dentro do daemon em Go |
| Painéis DG9VH (antigos) | CC0 e MIT | Podem servir de referência |
| Painel e scripts do Pi-Star | sem licença | **Não copiar nada.** Só ideias |
| WPSD Classic / Palisade | não confirmada / fechada | **Não copiar nada**, nem desenho ou texto |
| DVSwitch MMDVM_Bridge | binário fechado | Não depender |
| Ferramentas de modo cruzado (MMDVM_CM) | sem licença declarada | Usar só como binário instalado pelo usuário, ou reimplementar |
| **ESP32 MMDVM Hotspot CE** | **licença não comercial do PD2EMC e PD8JO** | Código **não** entra direto. Ver abaixo |

**O ponto delicado é a nossa própria CE.** Ela herdou a licença do original (radioamador, não
comercial, direitos do PD2EMC e PD8JO). Essa licença não combina com GPL. Caminho proposto:

- O código do Pi é **novo**, escrito do zero, sob **GPL-2.0-or-later** (casa com todo o ecossistema MMDVM
  e permite trazer código do upstream se um dia precisar).
- Da CE vêm **ideias, fluxos de tela, catálogo de redes e talkgroups (são dados públicos), traduções
  escritas por nós** e a identidade "CE".
- Antes de copiar qualquer arquivo da CE, **pedir ao PD2EMC e ao PD8JO** licença dupla para essas
  partes. Ele já está colaborando; é uma conversa simples.

**Nome:** não usar "Pi-Star", "WPSD", "W0CHP" nem "Palisade". "Compatível com MMDVM/MMDVM_HS" pode.
Sugestões: *Hotspot CE Pi*, *MMDVM Hotspot CE (Raspberry Pi)*, ou um nome próprio curto.

## 4. Arquitetura proposta

```
 rádio ⇄ modem MMDVM_HS ⇄ /dev/ttyAMA0
                              │
                     MMDVM-Host (G4KLX, GPL)  ──┐
         DMRGateway · YSFGateway · P25/NXDN ·   │  MQTT (mosquitto local)
         DStarGateway · APRS · DAPNET · M17 ────┤
                                                │
                     ┌──────────────────────────┴───────────┐
                     │  ce-pid (Go, binário único, ~15 MB)    │
                     │  · lê o JSON, guarda histórico (SQLite)│
                     │  · escreve os .ini, sobe/derruba gateways│
                     │  · API REST + WebSocket                │
                     │  · serve o app web (PWA)               │
                     │  · desenha o visor (OLED/TFT)          │
                     │  · botões/encoder pelo GPIO            │
                     └───────────────────────────────────────┘
                          │ HTTP/WebSocket          │ I2C/SPI
                 celular · PC · tablet          OLED / TFT / e-paper
```

Por que Go: um binário só, sem runtime, cabe folgado nos 512 MB do Zero 2 W, compila cruzado do Mac
para armv7/arm64 em segundos, e tem bibliotecas maduras de I2C/SPI/GPIO (periph.io) e MQTT.
Estimativa de memória (a confirmar na bancada): MMDVM-Host + 3 gateways ~40 MB, mosquitto ~5 MB,
daemon ~30 MB. Sobra muito.

Sistema: Raspberry Pi OS Lite **32 bits** no Zero 2 W (menos memória), 64 bits nos Pi 3/4/5.
Bluetooth desligado (UART PL011 no GPIO), log em RAM, zram.

## 5. O que dá para fazer (catálogo de possibilidades)

### 5.1 Base (o que o Pi-Star faz, refeito)
- Configuração completa pelo navegador: indicativo, ID, frequências, offset, color code, potência.
- Todos os modos do modem: DMR, YSF (com FCS e DG-ID), D-Star, P25, NXDN, M17, POCSAG/DAPNET, FM.
- Todas as redes DMR: BrandMeister, TGIF, FreeDMR, ADN, SystemX, DMR+, XLX (catálogo da CE, com
  master, porta, senha pública e RPTO por rede), várias redes ao mesmo tempo pelo DMRGateway.
- Last Heard, chamada atual, BER, RSSI, perda de pacote, por slot e por modo.
- Atualização do sistema e dos binários, backup e restauração da configuração num arquivo.
- Calibração do modem (MMDVMCal) guiada pela interface.

### 5.2 Trazido da CE (ideias e fluxos)
- Perfis nomeados (rede, servidor, frequência, color code, favoritos) trocados sem reiniciar.
- Menu de talkgroups do BrandMeister por região, favoritos, "um TG por vez", desligar TG pelo
  aparelho, chamada privada.
- BM LIVE (talkgroups ativos agora) e gestor de TGs estáticos do BM e do TGIF com a chave do usuário.
- Página ao vivo (mapa-múndi com a origem de cada chamada), tela "Hoje", estatísticas.
- Comandos remotos por chamada privada do próprio rádio (reiniciar, trocar perfil, IP em CW).
- Diagnóstico: ping ao master, motivo de recusa no login, qualidade do Wi-Fi, teste de jitter,
  arquivo de suporte sem senhas.
- Sete línguas na interface e no visor.
- Mapa anônimo da comunidade (opt-in), aviso de versão nova, canal estável e beta.

### 5.3 Só cabe no Raspberry
- **Histórico longo** em SQLite: meses de chamadas, busca por indicativo, gráficos por TG e por hora.
- **Gravação e escuta do áudio** dos modos abertos (M17/Codec2) direto no navegador. DMR/YSF dependem
  de vocoder AMBE: só com AMBE por hardware (ThumbDV/DV3000) ou serviço externo.
- **Modo cruzado** de verdade (YSF→DMR, DMR→YSF, YSF→P25/NXDN) escolhido na interface.
- **Vários visores**: OLED 0,96" e 1,3", TFT SPI 1,3"–2,8" (ST7789/ILI9341, colorido, como o da CE),
  e-paper para status parado, Nextion para quem já tem. Tela tipo CE com mapa, bandeira e chamada.
- **Botões e encoder** no GPIO para ter o mesmo "menu de um botão" da CE no Pi.
- **APRS de verdade**: gateway, posição fixa, e GPS do rádio DMR mostrado no mapa local.
- **POCSAG/DAPNET**: pager no ar.
- **Notificações**: Telegram, ntfy, e-mail quando um indicativo da lista aparece.
- **Registro de QSO** em ADIF com envio para QRZ/LoTW/eQSL (opcional, como o caderno da estação).
- **App instalável** (PWA) no celular e no PC, funcionando pela LAN, e acesso remoto opcional por
  Tailscale/WireGuard sem abrir porta.
- **API aberta** documentada (OpenAPI) e MQTT exposto opcionalmente para Home Assistant, Node-RED.
- **Multi-hotspot**: um painel que enxerga vários aparelhos (Pi e ESP32 CE) na mesma rede.
- **Métricas Prometheus** opcionais (o que o homelab já faz hoje com o wpsd-metrics).

### 5.4 Amarração com a CE (ESP32)
- **Mesma API** (`/api/...`) e o mesmo app web nos dois: o app detecta se fala com um ESP32 ou um Pi
  e mostra o que cada um suporta.
- Catálogo de redes e de talkgroups num formato comum (JSON), mantido num lugar só e usado pelos dois.
- Traduções num formato comum.
- Site único (hotspot.moretes.com) com a página do Pi como mais uma "placa" da família CE.

## 6. Riscos

- **Licença da CE** (seção 3): resolver com o PD2EMC antes de copiar arquivos.
- **Upstream mexe muito:** fixar versões do MMDVM-Host e dos gateways e seguir o `schema.json`.
  Tutoriais e binários antigos ainda supõem o visor dentro do MMDVMHost e a porta UDP.
- **Zero 2 W com pouca RAM:** medir na bancada antes de prometer funções pesadas.
- **Serial no Trixie:** há relato de Zero 2 perdendo o `/dev/ttyAMA0` após atualização. Testar.
- **Escopo:** é um projeto grande. Fatiar em versões pequenas e úteis (seção 7).

## 7. Roteiro proposto

| Fase | Entrega |
|---|---|
| 0. Bancada | Pi 3 B+ com MMDVM-Host oficial e DMRGateway compilados de versão fixa, mosquitto, captura do JSON real para testes; ambiente de compilação cruzada no Mac |
| 1. Núcleo | Daemon em Go: lê o MQTT, Last Heard, chamada atual, histórico, escreve os .ini do DMR, API + WebSocket. Visor SSD1306 com telas novas |
| 2. App web | PWA em 7 línguas com o fluxo da CE: primeira configuração, redes, talkgroups, perfis, ao vivo |
| 3. Imagem | Imagem pronta para gravar (pi-gen), primeira configuração por Wi-Fi de setup e pelo app |
| 4. Modos e redes | YSF/FCS, D-Star, P25, NXDN, M17, POCSAG, APRS, modo cruzado |
| 5. Hardware | TFT colorido e encoder; caixa impressa para Zero 2 W + HS_Hat + TFT |
| 6. Família CE | API comum com o ESP32, painel multi-hotspot, site único |

Primeiro marco que vale publicar: fases 0 a 2 rodando no Zero 2 W do PU2TQF no lugar da WPSD, com
backup da configuração atual guardado para voltar a qualquer momento.

## 8. Decisões pendentes (do Fernando)

1. Nome do projeto.
2. Licença do código novo (proposta: GPL-2.0-or-later).
3. Conversa com PD2EMC/PD8JO sobre reaproveitar partes da CE.
4. Visor alvo além do OLED atual (sugestão: TFT ST7789 240×240 ou 320×240, igual família da CE).
5. Quando trocar a WPSD do Zero 2 W pelo projeto (só depois da bancada).

## Fontes

- MMDVM-Host e ferramentas G4KLX: https://github.com/g4klx/MMDVM-Host , https://github.com/g4klx
- MMDVM-Display e MMDVM-Info: https://github.com/g4klx/MMDVM-Display , https://github.com/g4klx/MMDVM-Info
- Remoção do M17 do MMDVM: https://forums.radioreference.com/threads/removal-of-m17-from-the-mmdvm-project.490480/latest
- Fork M17: https://github.com/M17-Project/MMDVMHost , https://github.com/jancona/m17
- WPSD Palisade e termos: https://wpsd.radio , https://wpsd.radio/terms/
- Painel Pi-Star: https://github.com/AndyTaylorTweet/Pi-Star_DV_Dash
- Painéis DG9VH: https://github.com/dg9vh/MMDVMHost-Dashboard , https://github.com/dg9vh/MMDVMHost-Websocketboard
- Firmware MMDVM_HS: https://github.com/juribeparada/MMDVM_HS
- Raspberry Pi Zero 2 W e Trixie: https://www.raspberrypi.com/products/raspberry-pi-zero-2-w/ , https://www.raspberrypi.com/news/trixie-the-new-version-of-raspberry-pi-os/
