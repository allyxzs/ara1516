<p align="center"><img src="assets/demo.gif" alt="ARA 1516 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1516 logo" width="120"></p>

# ARA 1516 — Credit Score Explainer

**Mira qué factores mueven tu puntaje y qué palanca tocar primero.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1516/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1516 explica un puntaje de crédito ilustrativo de 300–1000 desde cinco factores (historial de pagos, uso del límite, antigüedad, variedad de cuentas y consultas recientes), muestra el aporte de cada factor y simula un plan de mejora ordenado por ganancia potencial.

- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión
- Gráfico SVG generado por el propio código (diff byte a byte en `make check`)
- Cero dependencias, solo biblioteca estándar
- UI: score gauge arc (accent #34d399), dark glass dashboard

## Interfaz

![ARA 1516](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1516 demo
./bin/ara1516 score exemplo/profile.json
./bin/ara1516 grafico assets/grafico.svg
./bin/ara1516 serve   # http://127.0.0.1:15160
make check
```

## Demo determinista (salida real)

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

## Ejemplo de entrada

[`exemplo/profile.json`](exemplo/profile.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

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

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1:15160`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos — lee esto

Solo un explicador educativo: no es tu puntaje real, no es un buró de crédito ni asesoramiento financiero o legal. Los puntajes reales usan modelos propietarios y datos de los burós; consulta tu informe oficial, impugna errores por canales oficiales y busca asesoría calificada para decisiones de deuda.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
