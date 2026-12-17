<p align="center"><img src="assets/logo.svg" width="96" alt="ARA 1088 logo"></p>

# ARA 1088 · Public Lighting Guardian

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

> Risk seen early is an accident that never happens.

![Demo](assets/demo.gif)

## What it does

Protects people from public-lighting risks before they become accidents: each street segment is scored from outages, exposed wiring, vandalism, fixture age and foot traffic, then queued by priority with a suggested next action.

- Transparent weighted risk score (0–100) per segment
- Heat matrix hero + priority queue with next action
- JSON in, JSON out — CLI and local API

![Screenshot](assets/print.png)

![Chart](assets/grafico.svg)

## Deterministic demo

Fictional, fixed data (reference date 2026-12-17), fully offline — same output every run.

```console
$ ./bin/ara1088 demo
{
  "agent": "ara1088",
  "reference_date": "2026-12-17",
  "segments": [
    {
      "name": "Terminal Norte",
      "outages": 4,
      "exposed_wiring": 4,
      "vandalism": 3,
      "age_years": 22,
      "foot_traffic": 10,
      "risk": 100,
      "priority": "critical",
      "action": "fix"
    },
    {
      "name": "Beco do Mercado",
      "outages": 11,
      "exposed_wiring": 2,
      "vandalism": 6,
      "age_years": 15,
      "foot_traffic": 6,
      "risk": 100,
      "priority": "critical",
      "action": "patrol"
    },
```

## Run it

```console
./bin/ara1088 serve          # http://127.0.0.1:10880
./bin/ara1088 demo           # deterministic offline demo (JSON)
./bin/ara1088 assess exemplo/trechos.json
./bin/ara1088 grafico assets/grafico.svg
./bin/ara1088 --version
```

Then open http://127.0.0.1:10880 — interface in English, Português and Español (selector in the header, preference saved; English by default).

## Local API

| Route | Description |
|---|---|
| `GET /` | Trilingual interface (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1088","porta":10880}` |
| `GET /api/demo` | Deterministic demo report (JSON) |
| `POST /api/assess` | Same report for your JSON input |

## Tests

```console
make check
```

Tests cover the core logic, the three interface dictionaries (identical key sets) and that the three READMEs exist and link to each other.

## Privacy

Runs only on `127.0.0.1:10880`. No external network, no CDN, no telemetry, zero dependencies (Go standard library only). Your data never leaves the machine.

## Honest limits

A triage heuristic over reported counts, not a safety certification. It cannot see a live wire, and no score replaces field inspection or the utility's procedures.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
