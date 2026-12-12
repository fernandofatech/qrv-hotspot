---
title: Primera configuración
description: Contraseña, indicativo, DMR ID, frecuencia, módem y red en el panel web de QRV.
---

# Primera configuración

Abre `http://<ip-of-the-pi>/`. El panel funciona en teléfono, tableta y computadora.

## 1. Define la contraseña de administrador

El aviso amarillo la pide. Mientras no exista una contraseña, cualquiera en tu red puede cambiar el
hotspot. Para leer (el panel en vivo, el historial, el mapa) nunca hace falta iniciar sesión; para
cambiar cualquier cosa, sí. El navegador recuerda la sesión.

## 2. Estación

**Menú → Estación**:

| Campo | Qué poner |
|---|---|
| Indicativo | el tuyo, p. ej. `PU2TQF` |
| DMR ID | 7 dígitos de radioid.net |
| Frecuencia RX / TX | la misma para un hat símplex (p. ej. 433.065 MHz); distintas para un hat dúplex |
| Código de color | lo habitual es 1; tu radio debe coincidir |
| Ubicación, latitud, longitud | se muestra en BrandMeister y en el mapa (basta con el nivel de ciudad) |
| Acceso | **Solo mi ID** (por defecto) o abierto a cualquiera |

!!! warning "Frecuencia"
    Usa una frecuencia permitida para hotspots en tu país y lejos de repetidoras y satélites.
    En Brasil, los hotspots símplex suelen estar entre 433.000 y 434.000 MHz.

## 3. Módem

Se importa de Pi-Star / WPSD si estaban. Para un hat nuevo, los valores por defecto sirven para un MMDVM_HS_Hat
en `/dev/ttyAMA0`. Si la radio escucha al hotspot pero el hotspot no escucha a la radio, ajusta el
**RX offset** (en Hz) hasta que el BER del medidor baje de 1 %.

## 4. Red DMR

**Menú → DMR**: elige la red de la lista (están todos los masters Homebrew públicos), escribe la
contraseña de hotspot de esa red y, para BrandMeister, la **SelfCare API key** si quieres
gestionar talkgroups desde el panel. El ID puede llevar un sufijo de hotspot (`724546502` para el segundo
hotspot de `7245465`).

## 5. Otros modos

Cada modo es una tarjeta con un interruptor: D-Star, YSF, P25, NXDN, M17, POCSAG y APRS. Enciende lo que
hacen tus radios; ver [Modos](modes/index.md).

**Guardar y aplicar** escribe todos los archivos de configuración y reinicia solo lo que cambió. Si un archivo
no cambió, nada se reinicia.

## 6. Prueba

- DMR: llamada privada al **9990** (loro de BrandMeister): te escuchas de vuelta.
- YSF: sala 00001 (loro). P25 y NXDN: TG 10.
- **Sistema → Diagnóstico → TEST** revisa la red, el DNS, los masters y los reflectores.
