# ARA 1600 — Bancada · Física do Cotidiano

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Uma bancada de cozinha que transforma barbante, moedas e régua em física de verdade.

## O que faz

A Bancada planeja experimentos de física seguros e práticos com materiais de casa. Informe os materiais que você tem, os minutos disponíveis e, se quiser, um tema (oscillation, forces, fluids, waves, optics, structures, heat, electricity); ela ordena um catálogo curado de 8 experimentos por cobertura de materiais e encaixe no tempo, listando o que você tem, o que falta, o que medir, o passo a passo e a nota de segurança de cada um.

![Print da interface](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## Demo

```sh
./bin/ara1600 demo
./bin/ara1600 plan exemplo/bancada.json
```

A demo (45 minutos, barbante/moedas/régua/cronômetro/livro/pano/papel) coloca o pêndulo em primeiro — tudo já está em casa — seguida dos demais experimentos com os materiais que faltam explícitos.

## Como rodar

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

## API (somente local)

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1600","porta":16000}` |
| `GET /api/demo` | Deterministic offline demo (JSON) |
| `POST /api/plan` | Main analysis (JSON in, JSON out) |

## Testes

```sh
make check
```

Tests cover the domain core, the three interface languages (same i18n keys in
EN/PT/ES, selector, linked READMEs) and the deterministic chart.

## Privacidade

Local-first: binds only to `127.0.0.1:16000`, standard library only, zero
dependencies, no external network, no CDN, no telemetry, no account.

## Limites honestos

Catálogo de 8 experimentos curados; os nomes de materiais são comparados literalmente (nomes em inglês no catálogo). A qualidade das medições depende do cronômetro e do cuidado — trate os resultados como estimativas, repita e tire a média.

Segurança: os experimentos evitam rede elétrica, chama aberta e químicos que não sejam comida, mas um adulto deve supervisionar crianças e a nota de segurança de cada experimento deve ser lida antes de começar. É um planejador educacional, não substitui professor ou supervisão de laboratório.

## Licença

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
