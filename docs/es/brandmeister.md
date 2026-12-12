---
title: Talkgroups de BrandMeister y automatización
description: Talkgroups estáticos y dinámicos, horarios, un talkgroup a la vez y liberación por inactividad con la SelfCare API key.
---

# Talkgroups de BrandMeister y automatización

Con la **SelfCare API key** de tu cuenta de BrandMeister (BrandMeister → SelfCare → Profile → API
keys), QRV gestiona los talkgroups del hotspot sin entrar al sitio de BrandMeister.

!!! warning "La clave es una contraseña"
    Da control sobre todos los equipos de tu cuenta. QRV la guarda en `settings.json` (modo 600)
    y nunca la vuelve a mostrar: el campo queda vacío y "sin cambios" conserva la guardada. Si alguna vez
    la pegas en un lugar público, revócala en BrandMeister y crea una nueva.

## Panel de talkgroups

El panel **BrandMeister** lista los talkgroups estáticos, dinámicos y temporizados del hotspot, con
sus nombres. Agrega o quita uno estático, o suelta los dinámicos. En la línea de comandos: `+724`,
`-724`, `drop`.

## Automatización (Menú → BrandMeister)

- **Horario**: mantiene un talkgroup estático durante una ventana semanal, p. ej. TG 7242 de lunes a viernes de 07:00
  a 09:30. Las ventanas pueden cruzar la medianoche.
- **Un talkgroup a la vez**: el talkgroup en el que transmites pasa a ser el único estático. Bueno para un
  hotspot símplex en un solo slot.
- **Liberación por inactividad**: suelta los talkgroups dinámicos después de N minutos sin tráfico.

## Sin la clave

Enlazar sigue funcionando como en la radio: transmite en un talkgroup para hacerlo dinámico, llamada privada al 4000 para
soltarlo, o escribe el talkgroup en el panel (envía lo mismo por el aire al master).
