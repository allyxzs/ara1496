<p align="center"><img src="assets/demo.gif" alt="ARA 1496 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1496 logo" width="120"></p>

# ARA 1496 — Planejador de Retorno de Amostras de Marte

**Cada tubo de amostra de Marte, uma só cadeia de volta para casa: orçamento de massa, selagem, cadeia de frio e notas de contenção — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1496/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1496 planeja uma cadeia de retorno de amostras de Marte a partir de um manifesto de tubos que você fornece (id, local de coleta, massa, selado ou não, temperatura, prioridade 1–5) e da capacidade de retorno. Ele calcula massa total vs. capacidade, percentual selado, status pronto/atenção/bloqueado por tubo, alertas de contenção (tubo não selado, temperatura acima do teto da cadeia de frio, massa total acima da capacidade), o progresso das sete etapas da cadeia (coletar → selar → depositar → recuperar → ascender → retornar → recebimento em contenção) e, quando excede a capacidade, quais tubos de baixa prioridade deixar para trás primeiro.

- Herói em cadeia de tubos: cápsulas ligadas, altura do enchimento = massa, âmbar = atenção, vermelho tracejado = bloqueado; clique num tubo para detalhes
- Pílulas de etapas com conclusão por etapa, barra de orçamento de massa e lista de notas de contenção
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1496](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar localmente

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1496 demo
./bin/ara1496 demo --lang pt
./bin/ara1496 plan exemplo/tubos.json
./bin/ara1496 grafico assets/grafico.svg
./bin/ara1496 serve   # http://127.0.0.1:14960
make check
```

## Demo determinística

```text
ARA 1496 — Mars Sample Return Planner (demo, 2026-12-18)
- T-01  Jezero Delta Front    16.4 g  P5   -38.0 C  sealed   ready
- T-06  Basalt Flow Unit      17.5 g  P3    -8.0 C  sealed   attention  [hot]
- T-08  Dune Field Edge       12.3 g  P1   -12.0 C  UNSEALED blocked  [unsealed,hot]
mass 119.8/180.0 g (66.56%, remaining 60.2 g) · sealed 6/8 (75.00%) · ready 5 · hottest T-06 -8.0 C · 4 alerts
chain: collect 100% -> seal 75% -> cache 63% -> fetch 63% -> ascend 63% -> return 63% -> containment 75%
```

## Entrada de exemplo

Veja [`exemplo/tubos.json`](exemplo/tubos.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. `temp_limit_c` é opcional e o padrão é −20 °C.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1496","porta":14960}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | planeja `{"capacity_g":180,"tubes":[...]}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:14960`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este é um planejador local ilustrativo com limiares inventados (incluindo o teto de −20 °C da cadeia de frio). **Não** é um protocolo oficial de proteção planetária e não substitui regras de missão da NASA/ESA, instalações de recebimento/contenção de amostras nem orientações de agências. O retorno real de amostras segue os requisitos de proteção planetária das agências de ponta a ponta.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
