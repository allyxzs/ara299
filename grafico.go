package main

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	contagem := contagemPorCategoria()
	var linhas strings.Builder
	maximo := 1
	for _, c := range categorias() {
		if contagem[c] > maximo {
			maximo = contagem[c]
		}
	}
	cores := []string{"#a3e635", "#38bdf8", "#c084fc", "#a3e635", "#38bdf8", "#c084fc", "#a3e635", "#38bdf8", "#c084fc", "#f472b6"}
	for i, c := range categorias() {
		y := 92 + i*40
		w := contagem[c] * 420 / maximo
		nome := strings.ReplaceAll(c, "&", "&amp;")
		fmt.Fprintf(&linhas, "<text x=\"28\" y=\"%d\" fill=\"#e7f9c0\" font-size=\"15\" font-family=\"sans-serif\">%s</text><rect x=\"380\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"%s\"/><text x=\"%d\" y=\"%d\" fill=\"#d9f99d\" font-size=\"15\" font-family=\"monospace\">%d</text>\n",
			y+16, nome, y, w, cores[i%len(cores)], 392+w, y+16, contagem[c])
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="980" height="530" viewBox="0 0 980 530">
<rect width="980" height="530" rx="28" fill="#050505"/>
<text x="28" y="48" fill="#a3e635" font-size="28" font-family="sans-serif" font-weight="bold">ARA 299 · Família 2xx por categoria</text>
<text x="28" y="74" fill="#9ca3af" font-size="15" font-family="sans-serif">97 agentes novos de comunicação e comunidades</text>
%s</svg>
`, linhas.String())
}
