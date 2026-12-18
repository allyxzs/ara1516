<p align="center"><img src="assets/demo.gif" alt="ARA 1516 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1516 logo" width="120"></p>

# ARA 1516 — Credit Score Explainer

**Veja quais fatores movem seu score — e qual alavanca puxar primeiro.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1516/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1516 explica um score de crédito ilustrativo de 300–1000 a partir de cinco fatores (histórico de pagamentos, uso do limite, idade do crédito, variedade de contas e consultas recentes), mostra a contribuição de cada fator e simula um plano de melhoria ordenado por ganho potencial.

- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline
- Gráfico SVG gerado pelo próprio código (diff byte a byte no `make check`)
- Zero dependências, só biblioteca padrão
- UI: score gauge arc (accent #34d399), dark glass dashboard

## Interface

![ARA 1516](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1516 demo
./bin/ara1516 score exemplo/profile.json
./bin/ara1516 grafico assets/grafico.svg
./bin/ara1516 serve   # http://127.0.0.1:15160
make check
```

## Demo determinística (saída real)

```text
{
  "agent": "ara1516",
  "reference_date": "2026-12-18",
  "headline": "701",
  "score": 701,
  "band": "good",
  "stats": [
    {
      "key": "stat1",
      "value": "701"
    },
    {
      "key": "stat2",
      "value": "good"
    },
    {
      "key": "stat3",
      "value": "46%"
    },
    {
      "key": "stat4",
      "value": "+108"
    }
  ],
  "rows": [
    {
      "title": "payment_history",
      "detail": "322 of 350 points · strong",
      "value": "92.0%"
    },
    {
      "title": "utilization",
      "detail": "162 of 300 points · weak",
      "value": "54.0%"
    },
    {
      "title": "credit_age",
      "detail": "90 of 150 points · ok",
      "value": "60.0%"
    },
    {
      "title": "account_mix",
      "detail": "60 of 100 points · ok",
      "value": "60.0%"
    },
    {
…
```

## Exemplo de entrada

[`exemplo/profile.json`](exemplo/profile.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

```json
{
  "payment_history_pct": 92,
  "utilization_pct": 46,
  "credit_age_years": 6,
  "account_mix": 3,
  "inquiries_12m": 2
}
```

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1516","porta":15160}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/score` | main analysis (JSON body like the example) |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:15160`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos — leia isto

Apenas explicador educacional — este não é seu score real, não é um birô de crédito e não é aconselhamento financeiro nem jurídico. Scores reais usam modelos proprietários e dados dos birôs; consulte seu relatório oficial, conteste erros pelos canais oficiais e busque orientação qualificada para decisões de dívida.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
