<p align="center"><img src="assets/demo.gif" alt="ARA 1496 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1496 logo" width="120"></p>

# ARA 1496 — Planificador de Retorno de Muestras de Marte

**Cada tubo de muestra de Marte, una sola cadena de vuelta a casa: presupuesto de masa, sellado, cadena de frío y notas de contención — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1496/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1496 planifica una cadena de retorno de muestras de Marte a partir de un manifiesto de tubos que aportas (id, sitio de recogida, masa, sellado o no, temperatura, prioridad 1–5) y la capacidad de retorno. Calcula masa total vs. capacidad, porcentaje sellado, estado listo/atención/bloqueado por tubo, alertas de contención (tubo sin sellar, temperatura sobre el techo de la cadena de frío, masa total sobre la capacidad), el progreso de las siete etapas de la cadena (recoger → sellar → depositar → recuperar → ascender → retornar → recepción en contención) y, cuando supera la capacidad, qué tubos de baja prioridad dejar atrás primero.

- Héroe en cadena de tubos: cápsulas enlazadas, altura del llenado = masa, ámbar = atención, rojo discontinuo = bloqueado; haz clic en un tubo para ver detalles
- Píldoras de etapas con finalización por etapa, barra de presupuesto de masa y lista de notas de contención
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1496](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1496 demo
./bin/ara1496 demo --lang es
./bin/ara1496 plan exemplo/tubos.json
./bin/ara1496 grafico assets/grafico.svg
./bin/ara1496 serve   # http://127.0.0.1:14960
make check
```

## Demo determinista

```text
ARA 1496 — Mars Sample Return Planner (demo, 2026-12-18)
- T-01  Jezero Delta Front    16.4 g  P5   -38.0 C  sealed   ready
- T-06  Basalt Flow Unit      17.5 g  P3    -8.0 C  sealed   attention  [hot]
- T-08  Dune Field Edge       12.3 g  P1   -12.0 C  UNSEALED blocked  [unsealed,hot]
mass 119.8/180.0 g (66.56%, remaining 60.2 g) · sealed 6/8 (75.00%) · ready 5 · hottest T-06 -8.0 C · 4 alerts
chain: collect 100% -> seal 75% -> cache 63% -> fetch 63% -> ascend 63% -> return 63% -> containment 75%
```

## Entrada de ejemplo

Consulta [`exemplo/tubos.json`](exemplo/tubos.json): datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. `temp_limit_c` es opcional y por defecto es −20 °C.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1496","porta":14960}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | planifica `{"capacity_g":180,"tubes":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:14960`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este es un planificador local ilustrativo con umbrales inventados (incluido el techo de −20 °C de la cadena de frío). **No** es un protocolo oficial de protección planetaria y no sustituye las reglas de misión de NASA/ESA, las instalaciones de recepción/contención de muestras ni las indicaciones de agencias. El retorno real de muestras sigue los requisitos de protección planetaria de las agencias de principio a fin.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
