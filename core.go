// Guardião de Iluminação Pública — núcleo: risco por trecho e fila de prioridade.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type Trecho struct {
	Name          string `json:"name"`
	Outages       int    `json:"outages"`
	ExposedWiring int    `json:"exposed_wiring"`
	Vandalism     int    `json:"vandalism"`
	AgeYears      int    `json:"age_years"`
	FootTraffic   int    `json:"foot_traffic"`
}

type TrechoAvaliado struct {
	Trecho
	Risk     float64 `json:"risk"`
	Priority string  `json:"priority"`
	Action   string  `json:"action"`
}

type Resumo struct {
	Segments      int     `json:"segments"`
	CriticalHigh  int     `json:"critical_high"`
	MaxRisk       float64 `json:"max_risk"`
	ExposedWiring int     `json:"exposed_wiring"`
}

type Relatorio struct {
	Agent         string           `json:"agent"`
	ReferenceDate string           `json:"reference_date"`
	Segments      []TrechoAvaliado `json:"segments"`
	Summary       Resumo           `json:"summary"`
}

// Risco 0–100, pesos transparentes: fiação exposta pesa mais (choque),
// depois vandalismo, apagões, idade e fluxo de pedestres.
func Risco(t Trecho) float64 {
	r := float64(t.Outages)*4 + float64(t.ExposedWiring)*11 + float64(t.Vandalism)*5 +
		float64(t.AgeYears)*0.7 + float64(t.FootTraffic)*1.2
	return math.Min(100, math.Round(r*100)/100)
}

func Prioridade(risco float64) string {
	switch {
	case risco >= 70:
		return "critical"
	case risco >= 45:
		return "high"
	case risco >= 25:
		return "watch"
	default:
		return "good"
	}
}

func Acao(t Trecho, risco float64) string {
	switch {
	case t.ExposedWiring >= 3:
		return "fix"
	case t.Vandalism >= 4:
		return "patrol"
	case risco >= 25:
		return "inspect"
	default:
		return "watch"
	}
}

func DemoTrechos() []Trecho {
	return []Trecho{
	{"Av. Central — quadra 4", 6, 3, 2, 18, 9},
	{"Passarela do Rio", 4, 1, 3, 12, 7},
	{"Rua das Flores", 2, 0, 1, 6, 5},
	{"Terminal Norte", 4, 4, 3, 22, 10},
	{"Beco do Mercado", 11, 2, 6, 15, 6},
	{"Praça da Matriz", 1, 0, 0, 4, 8},
	}
}

func Avaliar(trechos []Trecho) (Relatorio, error) {
	if len(trechos) == 0 {
		return Relatorio{}, fmt.Errorf("no segments")
	}
	rel := Relatorio{Agent: "ara1088", ReferenceDate: "2026-12-17"}
	for _, t := range trechos {
		if t.Name == "" || t.Outages < 0 || t.ExposedWiring < 0 || t.Vandalism < 0 {
			return Relatorio{}, fmt.Errorf("invalid segment %q", t.Name)
		}
		r := Risco(t)
		p := Prioridade(r)
		rel.Segments = append(rel.Segments, TrechoAvaliado{t, r, p, Acao(t, r)})
		rel.Summary.ExposedWiring += t.ExposedWiring
		if p == "critical" || p == "high" {
			rel.Summary.CriticalHigh++
		}
		if r > rel.Summary.MaxRisk {
			rel.Summary.MaxRisk = r
		}
	}
	sort.SliceStable(rel.Segments, func(i, j int) bool {
		return rel.Segments[i].Risk > rel.Segments[j].Risk
	})
	rel.Summary.Segments = len(trechos)
	return rel, nil
}

func RelatorioJSON(trechos []Trecho) (string, error) {
	rel, err := Avaliar(trechos)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(rel)
	return string(b), err
}
