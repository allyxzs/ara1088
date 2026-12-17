<p align="center"><img src="assets/logo.svg" width="96" alt="ARA 1088 logo"></p>

# ARA 1088 · Guardián del Alumbrado Público

[English](README.md) · [Português](README.pt-BR.md) · **Español**

> Riesgo visto temprano es accidente que no ocurre.

![Demo](assets/demo.gif)

## Qué hace

Protege y previene riesgos del alumbrado público antes de que sean accidente: cada tramo se puntúa por apagones, cableado expuesto, vandalismo, edad de luminarias y flujo peatonal, y entra en una cola de prioridad con la próxima acción sugerida.

- Puntuación de riesgo ponderada y transparente (0–100) por tramo
- Matriz de calor + cola de prioridad con próxima acción
- JSON entra, JSON sale — CLI y API local

![Screenshot](assets/print.png)

![Chart](assets/grafico.svg)

## Demo determinista

Datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión — misma salida en cada ejecución.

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

## Cómo ejecutarlo

```console
./bin/ara1088 serve          # http://127.0.0.1:10880
./bin/ara1088 demo           # deterministic offline demo (JSON)
./bin/ara1088 assess exemplo/trechos.json
./bin/ara1088 grafico assets/grafico.svg
./bin/ara1088 --version
```

Luego abre http://127.0.0.1:10880 — interfaz en inglés, portugués y español (selector arriba, preferencia guardada; inglés por defecto).

## API local

| Route | Description |
|---|---|
| `GET /` | Trilingual interface (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1088","porta":10880}` |
| `GET /api/demo` | Deterministic demo report (JSON) |
| `POST /api/assess` | Same report for your JSON input |

## Pruebas

```console
make check
```

Las pruebas cubren el núcleo, los tres diccionarios de la interfaz (mismo conjunto de claves) y que los tres README existen y se enlazan.

## Privacidad

Corre solo en `127.0.0.1:10880`. Sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar de Go). Tus datos nunca salen de la máquina.

## Límites honestos

Heurística de triaje sobre conteos relatados, no certificación de seguridad. No ve un cable con tensión, y ninguna puntuación reemplaza la inspección de campo ni el procedimiento de la concesionaria.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
