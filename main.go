package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func titulo(lang string) string {
	switch lang {
	case "pt":
		return "Guardião de Iluminação Pública"
	case "es":
		return "Guardián del Alumbrado Público"
	default:
		return "Public Lighting Guardian"
	}
}

func main() {
	lang := "en"
	var pos []string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			pos = append(pos, args[i])
		}
	}
	cmd := ""
	if len(pos) > 0 {
		cmd = pos[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1088 1.0.0")
	case "demo":
		fmt.Fprintf(os.Stderr, "ARA 1088 · %s\n", titulo(lang))
		s, err := RelatorioJSON(DemoTrechos())
		if err != nil {
			fatal(err)
		}
		fmt.Println(s)
	case "assess":
		if len(pos) < 2 {
			fatal(fmt.Errorf("usage: ara1088 assess <trechos.json>"))
		}
		dados, err := os.ReadFile(pos[1])
		if err != nil {
			fatal(err)
		}
		var trechos []Trecho
		if err := json.Unmarshal(dados, &trechos); err != nil {
			fatal(err)
		}
		s, err := RelatorioJSON(trechos)
		if err != nil {
			fatal(err)
		}
		fmt.Println(s)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(pos) > 1 {
			destino = pos[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("grafico:", destino)
	case "serve":
		if err := serve(); err != nil {
			fatal(err)
		}
	default:
		fmt.Printf("ARA 1088 · %s 1.0.0\nusage: ara1088 <demo|assess <file>|grafico [file]|serve|--version> [--lang en|pt|es]\n", titulo(lang))
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
