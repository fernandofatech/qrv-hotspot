---
title: Talkgroups do BrandMeister e automação
description: Talkgroups estáticos e dinâmicos, agenda, um talkgroup por vez e queda por inatividade com a chave de API do SelfCare.
---

# Talkgroups do BrandMeister e automação

Com a **chave de API do SelfCare** da sua conta no BrandMeister (BrandMeister → SelfCare → Profile →
API keys), o QRV gerencia os talkgroups do hotspot sem precisar do site do BrandMeister.

!!! warning "A chave é uma senha"
    Ela dá controle sobre todos os aparelhos da sua conta. O QRV guarda a chave em `settings.json`
    (modo 600) e nunca mostra de volta: o campo fica vazio e "sem mudança" mantém a que está
    guardada. Se um dia colar a chave em algum lugar público, revogue no BrandMeister e crie outra.

## Painel de talkgroups

O painel **BrandMeister** lista os talkgroups estáticos, dinâmicos e temporizados do hotspot, com
os nomes. Adicione ou remova um estático, ou derrube os dinâmicos. Na linha de comando: `+724`,
`-724`, `drop`.

## Automação (Menu → BrandMeister)

- **Agenda**: mantém um talkgroup estático numa janela semanal, por exemplo o TG 7242 em dias úteis
  das 07:00 às 09:30. As janelas podem passar da meia-noite.
- **Um TG por vez**: o talkgroup em que você transmite vira o único estático. Bom para um hotspot
  simplex num slot só.
- **Queda por inatividade**: derruba os talkgroups dinâmicos depois de N minutos sem tráfego.

## Sem a chave

O link continua funcionando do jeito do rádio: transmita num talkgroup para deixá-lo dinâmico,
chamada privada para 4000 para derrubar, ou digite o talkgroup no painel (ele manda a mesma coisa
pelo ar até o master).
