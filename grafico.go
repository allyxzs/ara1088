package main

import (
	"fmt"
	"strings"
)

// grafico.svg determinístico: risco por trecho, já em ordem de prioridade.
func GraficoSVG() string {
	rel, _ := Avaliar(DemoTrechos())
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 460\" font-family=\"sans-serif\">\n")
	b.WriteString("<rect width=\"900\" height=\"460\" fill=\"#070b16\"/>\n")
	b.WriteString("<text x=\"40\" y=\"48\" font-size=\"24\" font-weight=\"bold\" fill=\"#eef2ff\">ARA 1088 · Public Lighting Guardian</text>\n")
	b.WriteString("<text x=\"40\" y=\"76\" font-size=\"14\" fill=\"#9aa7c7\">Risk score (0–100) by segment — demo data</text>\n")
	for i, s := range rel.Segments {
		y := 110 + i*54
		cor := "#3ddc84"
		switch {
		case s.Risk >= 70:
			cor = "#ff4757"
		case s.Risk >= 45:
			cor = "#ff6b6b"
		case s.Risk >= 25:
			cor = "#ffb35c"
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"15\" fill=\"#eef2ff\">%s</text>\n", y+16, s.Name)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"470\" height=\"22\" rx=\"11\" fill=\"#ffffff\" opacity=\"0.08\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%.1f\" height=\"22\" rx=\"11\" fill=\"%s\"/>\n", y, 470*s.Risk/100, cor)
		fmt.Fprintf(&b, "<text x=\"786\" y=\"%d\" font-size=\"15\" font-weight=\"bold\" fill=\"%s\">%.0f</text>\n", y+16, cor, s.Risk)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
