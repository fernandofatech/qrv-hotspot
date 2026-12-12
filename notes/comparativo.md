# Comparativo: quem já substituiu ou modificou o Pi-Star (pesquisa de 12/12/2026)

Fonte: pesquisa na web (GitHub API, issues, fóruns). Uso: ideias e lições. Código só dos projetos com licença compatível.

## Os que mais importam para o QRV

| Projeto | Licença | O que tirar dele |
|---|---|---|
| [GoSpot](https://github.com/shaposhnikoff/gospot-radio) (Go + Svelte, v0.12.7) | GPL-2.0+ | Mais parecido com o QRV. Escrita de config validada e revertida se o serviço não volta; assistente que força trocar senha; CLI `--json`; `/kiosk`; reinício de gateway com orçamento; restaura o zip de backup do Pi-Star; imagem testada no CI |
| [Pi-Star_OS](https://github.com/MW0MWZ/Pi-Star_OS) + [RasPINE](https://github.com/MW0MWZ/RasPINE) (MW0MWZ, 2026) | GPL-2.0 | Root A/B com rollback após 3 boots ruins, `/data` persistente, logs em tmpfs, `config.txt` na partição de boot (lido e apagado), SSH só com chave, watchdog com limite de reboots |
| [m17-hotspot-os](https://github.com/jancona/m17-hotspot-os) | GPL-2.0 | Zero 2 W + hat; update assinado A/B; AP de setup pelo celular; log de atividade de 1 linha por evento |
| [MMDVM-Display](https://github.com/g4klx/MMDVM-Display) / [MMDVM-Info](https://github.com/g4klx/MMDVM-Info) | GPL-2.0 | Contrato JSON do MQTT, driver SSD1306/Nextion; ini em JSON com segredos filtrados |
| [n0mjs710/mmdvm-dash](https://github.com/n0mjs710/mmdvm-dash) | GPL-3.0 | Pílula por modo (existe / rede conectada / ativo, respeitando hang); filtro "só problemas"; `?demo` |
| [MMDVM_DL9MJ_Dash](https://github.com/myzinsky/MMDVM_DL9MJ_Dash) | BSD-3 | Last heard em RAM, filtro TS1/TS2, envio para Wavelog |
| [wpsd-mmdvm-live](https://github.com/imagesafari/wpsd-mmdvm-live) | indefinida | Medição: WPSD com 1 aba no Zero 2 W vai de 4% a 37% de CPU. Push, nunca polling |

Só ideias (sem licença ou fechados): Pi-Star_DV_Dash, WPSD, Pi-Star MCP, iu2naf, Mauro-go, NextionDriver, WPSD-in-home-assistant, openSPOT.

## Checklist de recursos (✅ já no QRV, ⏳ falta)

- ✅ Push por SSE; ✅ last heard com BER/duração/nome; ✅ i18n; ✅ PWA escura; ✅ escrita atômica do ini; ✅ senha mascarada e preservada; ✅ OLED pelo nosso driver; ✅ broker em localhost; ✅ importação da config existente; ✅ troca reversível (`qrv on/off`)
- ⏳ Pílulas de modo (existe / rede / ativo); ✅ rollback automático se o núcleo não subir após salvar; ⏳ trocar senha obrigatória no primeiro uso + HTTPS no admin
- ⏳ Gestão de TGs do BrandMeister pela API (estáticos/dinâmicos); ⏳ prévia das regras do DMRGateway; ⏳ teste de jitter
- ⏳ Assistente de primeira configuração; ⏳ AP de setup + `qrv-config.txt` na partição de boot; ⏳ várias redes Wi-Fi
- ⏳ Backup exportar/importar (aceitar zip do Pi-Star); ⏳ modo especialista (ini cru)
- ⏳ Filtro "só problemas" nos logs; ⏳ última linha de erro por serviço; ⏳ reinício com orçamento
- ✅ APRS, DAPNET/POCSAG, YSF/P25/NXDN, M17 (v1.0.0)
- ✅ Gravar firmware do modem com log ao vivo e confirmação do modelo
- ⏳ Imagem própria: A/B ou apt assinado, logs em tmpfs, `/data`, NTP antes de TLS
- ⏳ MQTT discovery do Home Assistant; ⏳ CLI `qrv --json`; ⏳ `/kiosk`

## Armadilhas que os outros já pisaram

- Rootfs read-only confunde (Pi-Star). Melhor: tmpfs para logs e `/data` separada.
- Update sem A/B + queda de energia = cartão perdido.
- Painel sem login e senha padrão; já houve RCE (CVE-2022-45182 no Pi-Star).
- Polling pesado derruba o Zero 2 W.
- Senha do BM apagada ao aplicar, aspas quebrando o ini, senha antiga sobrando ao trocar de rede. (QRV: senha nunca volta para a tela; vazio mantém a atual.)
- Serviço "ativo" no systemd mas morto por config vazia (ex.: `UARTPort` em branco). Validar antes de gravar.
- IDs e host files ausentes nas primeiras horas, TLS do radioid falhando. (QRV: semear com a lista existente.)
- Auto-detecção errada simplex/duplex: sempre confirmar com o usuário.
- Desgaste do SD por log e last heard gravados a cada evento.
- Sem RTC, hora errada no boot quebra TLS: esperar NTP.
- Rewrite do DMRGateway incompreensível: gerar e mostrar a prévia.
- MMDVM-Host não tem `Enable=0` no MQTT: sem mosquitto enche o log.
- Last heard global duplicado em redes linkadas.
