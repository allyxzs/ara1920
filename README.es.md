<p align="center"><img src="assets/demo.gif" alt="ARA 1920 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1920 logo" width="120"></p>

# ARA 1920 — Meat Cuts Atlas

**Cada corte en el diagrama, con método, temperatura objetivo y alertas honestas de seguridad alimentaria.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1920/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1920 es un atlas local de cortes de carne: indica cortes con peso, grosor y punto deseado y devuelve la zona del diagrama, el método correcto, temperaturas objetivo y de retirada (con calor residual), tiempo estimado de cocción y reposo, porciones y una alerta clara cuando el punto pedido queda bajo el mínimo de seguridad alimentaria de ese animal.

- Diagrama de carnicero con zonas encendidas por tu selección
- Catálogo de cortes de res, cerdo, cordero y pollo con método por corte
- Escala de punto de poco hecho a muy hecho con temperatura de retirada
- Mínimo de seguridad marcado por animal (pollo 74 °C, cerdo 63 °C)
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1920](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1920 demo
./bin/ara1920 atlas exemplo/cortes.json
./bin/ara1920 grafico assets/grafico.svg
./bin/ara1920 serve   # http://127.0.0.1:19200
make check
```

## Demo determinista

```text
ARA 1920 — Meat Cuts Atlas (demo, 2026-12-18)
brisket          beef     zone chuck      low-slow  well         target 90 C pull 90 C · cook 270 min · rest 45 min · 10.0 servings · safe
lamb rack        lamb     zone rib        roast     medium       target 60 C pull 56 C · cook 39 min · rest 10 min · 3.3 servings · WARNING below safety minimum 63 C
ribeye           beef     zone rib        grill     medium-rare  target 54 C pull 52 C · cook 16 min · rest 10 min · 1.8 servings · WARNING below safety minimum 63 C
pork chop        pork     zone loin       pan       medium       target 60 C pull 58 C · cook 10 min · rest 5 min · 1.3 servings · WARNING below safety minimum 63 C
chicken breast   poultry  zone whole bird pan       well         target 74 C pull 72 C · cook 10 min · rest 5 min · 1.1 servings · safe
total 3.16 kg · longest cook 270 min · 3 safety warning(s)
```

## Entrada de ejemplo

[`exemplo/cortes.json`](exemplo/cortes.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1920","porta":19200}` — comprobación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/atlas` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:19200`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: los tiempos son estimaciones por grosor y método — verifica siempre con termómetro de sonda. Un punto bajo el mínimo de seguridad (sobre todo pollo y carne molida) tiene riesgo real; el atlas lo marca, pero no lo hace seguro. No sustituye la guía oficial de seguridad alimentaria.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
