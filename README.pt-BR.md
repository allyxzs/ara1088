<p align="center"><img src="assets/logo.svg" width="96" alt="ARA 1088 logo"></p>

# ARA 1088 · Guardião de Iluminação Pública

[English](README.md) · **Português** · [Español](README.es.md)

> Risco visto cedo é acidente que não acontece.

![Demo](assets/demo.gif)

## O que faz

Protege e previne riscos em iluminação pública antes que virem acidente: cada trecho é pontuado por apagões, fiação exposta, vandalismo, idade das luminárias e fluxo de pedestres, e entra numa fila de prioridade com a próxima ação sugerida.

- Pontuação de risco ponderada e transparente (0–100) por trecho
- Matriz de calor + fila de prioridade com próxima ação
- JSON entra, JSON sai — CLI e API local

![Screenshot](assets/print.png)

![Chart](assets/grafico.svg)

## Demo determinística

Dados fictícios e fixos (data de referência 2026-12-17), totalmente offline — mesma saída em toda execução.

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

## Como rodar

```console
./bin/ara1088 serve          # http://127.0.0.1:10880
./bin/ara1088 demo           # deterministic offline demo (JSON)
./bin/ara1088 assess exemplo/trechos.json
./bin/ara1088 grafico assets/grafico.svg
./bin/ara1088 --version
```

Depois abra http://127.0.0.1:10880 — interface em inglês, português e espanhol (seletor no topo, preferência salva; inglês é o padrão).

## API local

| Route | Description |
|---|---|
| `GET /` | Trilingual interface (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1088","porta":10880}` |
| `GET /api/demo` | Deterministic demo report (JSON) |
| `POST /api/assess` | Same report for your JSON input |

## Testes

```console
make check
```

Os testes cobrem o núcleo, os três dicionários da interface (mesmo conjunto de chaves) e a existência/link dos três READMEs.

## Privacidade

Roda só em `127.0.0.1:10880`. Sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão de Go). Seus dados nunca saem da máquina.

## Limites honestos

Heurística de triagem sobre contagens relatadas, não certificação de segurança. Não enxerga fio energizado, e nenhuma pontuação substitui inspeção de campo ou o procedimento da concessionária.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
