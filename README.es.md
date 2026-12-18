# ARA 1600 — Bancada · Física do Cotidiano

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Un banco de cocina que convierte cuerda, monedas y regla en física de verdad.

## Qué hace

Bancada planifica experimentos de física seguros y prácticos con materiales de casa. Indica los materiales que tienes, los minutos disponibles y, si quieres, un tema (oscillation, forces, fluids, waves, optics, structures, heat, electricity); ordena un catálogo curado de 8 experimentos por cobertura de materiales y ajuste de tiempo, con lo que tienes, lo que falta, qué medir, el paso a paso y la nota de seguridad.

![Captura de la interfaz](assets/print.png)

![Gráfico generado por el propio código](assets/grafico.svg)

## Demo

```sh
./bin/ara1600 demo
./bin/ara1600 plan exemplo/bancada.json
```

La demo (45 minutos, cuerda/monedas/regla/cronómetro/libro/tela/papel) pone el péndulo primero — todo ya está en casa — seguida de los demás experimentos con los materiales faltantes explícitos.

## Cómo ejecutarlo

```sh
make test
make demo
make serve   # http://127.0.0.1:16000
```

The web interface is fully trilingual (English by default, Português and
Español in the EN/PT/ES selector; the choice is saved in localStorage).
A interface web é trilíngue completa (inglês padrão, português e espanhol no
seletor EN/PT/ES, preferência salva). La interfaz web es trilingüe completa
(inglés por defecto, portugués y español en el selector EN/PT/ES).

## API (solo local)

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1600","porta":16000}` |
| `GET /api/demo` | Deterministic offline demo (JSON) |
| `POST /api/plan` | Main analysis (JSON in, JSON out) |

## Pruebas

```sh
make check
```

Tests cover the domain core, the three interface languages (same i18n keys in
EN/PT/ES, selector, linked READMEs) and the deterministic chart.

## Privacidad

Local-first: binds only to `127.0.0.1:16000`, standard library only, zero
dependencies, no external network, no CDN, no telemetry, no account.

## Límites honestos

Catálogo de 8 experimentos curados; los nombres de materiales se comparan literalmente (nombres en inglés en el catálogo). La calidad de las mediciones depende del cronómetro y del cuidado: trata los resultados como estimaciones, repite y promedia.

Seguridad: los experimentos evitan la red eléctrica, la llama abierta y químicos que no sean comida, pero un adulto debe supervisar a los niños y la nota de seguridad de cada experimento debe leerse antes de empezar. Es un planificador educativo, no sustituye a un docente ni la supervisión de laboratorio.

## Licencia

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
