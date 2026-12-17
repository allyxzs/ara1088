package main

import (
	"os"
	"strings"
	"testing"
)

func TestRiscoEPrioridade(t *testing.T) {
	alto := Trecho{"X", 10, 4, 5, 20, 10}
	if Risco(alto) != 100 || Prioridade(Risco(alto)) != "critical" {
		t.Fatalf("risco alto: %v", Risco(alto))
	}
	baixo := Trecho{"Y", 0, 0, 0, 2, 3}
	if Prioridade(Risco(baixo)) != "good" || Acao(baixo, Risco(baixo)) != "watch" {
		t.Fatalf("risco baixo: %v", Risco(baixo))
	}
	if Acao(Trecho{"Z", 0, 3, 0, 0, 0}, 33) != "fix" {
		t.Fatal("fiação exposta deveria mandar isolar/reparar")
	}
}

func TestDemoOrdenadaEExemplo(t *testing.T) {
	rel, err := Avaliar(DemoTrechos())
	if err != nil || rel.Summary.Segments != 6 {
		t.Fatalf("demo: %v %+v", err, rel.Summary)
	}
	for i := 1; i < len(rel.Segments); i++ {
		if rel.Segments[i-1].Risk < rel.Segments[i].Risk {
			t.Fatal("fila de prioridade fora de ordem")
		}
	}
	if _, err := os.Stat("exemplo/trechos.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := Avaliar(nil); err == nil {
		t.Fatal("lista vazia deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#ff6b6b") {
		t.Fatal("grafico instável ou sem acento")
	}
}
