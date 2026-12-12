---
title: El panel de radio
description: Panel frontal, LCD, teclas, medidores, mapa y los paneles de la app web de QRV.
---

# El panel de radio

La pestaña **Radio** es el panel frontal de una radio que cabe en una pantalla: en una computadora todo va
lado a lado, en un teléfono en vertical se apila con un teclado numérico, en horizontal vuelve a dos columnas.

![Panel de radio en una computadora](../img/web/radio-desktop.png){ loading=lazy }

<div class="grid" markdown>

![En el teléfono](../img/web/radio-phone.png){ loading=lazy }

![Historial](../img/web/history.png){ loading=lazy }

</div>

## LCD

Muestra el modo, a qué estás enlazado (talkgroup, reflector, sala), la posición del canal en la
lista y, durante una llamada, quién habla: indicativo, nombre, ciudad, talkgroup, slot, duración y BER.
**VFO** o **MEM** a la izquierda indica si las flechas recorren la lista completa del modo o tu
[codeplug](codeplug.md).

En una pantalla táctil, desliza el LCD hacia los lados para cambiar de canal y hacia arriba o abajo para cambiar de modo.

## Teclas

| Tecla | Hace |
|---|---|
| **V/M** | VFO ⇄ MEM |
| **ENT** | enlaza el canal del LCD |
| **MOD** | letra del módulo (D-Star, XLX, M17) |
| **CW** | envía el ID en CW ahora |
| **LINK / UNLINK** | enlazar / desenlazar; en DMR, UNLINK suelta los talkgroups dinámicos |
| **RST** | reinicia el módem (pulsa dos veces): MMDVM-Host se reinicia y el módem se recarga |
| **MAP** | el mapa a pantalla completa |
| **CMD** | la [línea de comandos](command-line.md) |

Los LED sobre el LCD son los modos: encendido = activo, parpadeando = enlazando, rojo = falló la red.

## Medidores

- **RX**: señal de la radio que está transmitiendo al hotspot en este momento (unidades S, IARU S9 = −93 dBm)
  y su tasa de error de bits; entre llamadas, la última llamada por RF.
- **TX**: nivel de RF y la potencia de salida estimada del módem, con las frecuencias.
- **Enlace**: señal y SSID del Wi-Fi, o cable.
- **CPU**: temperatura, carga, memoria libre, tiempo encendido.

Qué medidores se muestran, la densidad del panel y el mapa están en **Vista** (++shift+v++).

## Mapa

A quién escuchas, ubicado en el centro de su estado o país (nunca la dirección exacta), con una línea
hasta tu estación. Se ajusta al área que tiene tráfico.

## Paneles

Debajo del panel: **Escuchados** (últimos escuchados, con filtros), **BrandMeister** (los talkgroups del
hotspot: estáticos, dinámicos, temporizados, con agregar/quitar) y **Codeplug**.

## Otras pestañas

- **Historial**: cada llamada, con búsqueda, duración, BER, pérdida y la red.
- **Menú**: todos los ajustes, una tarjeta por modo.
- **Sistema**: servicios, logs en vivo, diagnóstico, memorias (perfiles), respaldo, Wi-Fi, firmware del módem,
  reiniciar, rearrancar y apagar.
