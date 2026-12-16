package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Agente é um item do catálogo da família ARA 2xx.
type Agente struct {
	Numero    int    `json:"numero"`
	Nome      string `json:"nome"`
	Funcao    string `json:"funcao"`
	Categoria string `json:"categoria"`
	Faixa     string `json:"faixa"`
	Linguagem string `json:"linguagem"`
	Porta     int    `json:"porta"`
}

// NotaHonesta registra o que já existia antes deste lote.
const NotaHonesta = "97 agentes novos (ara201–ara299, exceto ara202 e ara225); ara200, ara202 e ara225 já existiam e não foram tocados."

func categoriaDe(n int) string {
	switch {
	case n <= 211:
		return "Comunicação pessoal"
	case n <= 220:
		return "Comunidades e vizinhança"
	case n <= 230:
		return "Vínculos e mediação"
	case n <= 240:
		return "Organização coletiva"
	case n <= 250:
		return "Canais e colaboração"
	case n <= 260:
		return "Vida em grupo"
	case n <= 270:
		return "Cultura e cuidado"
	case n <= 280:
		return "Diversidade e profissões"
	case n <= 290:
		return "Educação, saúde e confiança"
	default:
		return "Presença, memória e central"
	}
}

func faixaDe(n int) string {
	inicio := (n / 10) * 10
	return fmt.Sprintf("%d–%d", inicio, inicio+9)
}

// linguagemDe segue a rotação da família: Go, TypeScript, Python, Rust.
func linguagemDe(n int) string {
	switch n % 4 {
	case 3:
		return "Go"
	case 0:
		return "TypeScript"
	case 1:
		return "Python"
	default:
		return "Rust"
	}
}

func catalogo() []Agente {
	agentes := make([]Agente, 0, len(catalogoDados))
	for _, d := range catalogoDados {
		agentes = append(agentes, Agente{
			Numero: d.Numero, Nome: d.Nome, Funcao: d.Funcao,
			Categoria: categoriaDe(d.Numero), Faixa: faixaDe(d.Numero),
			Linguagem: linguagemDe(d.Numero), Porta: d.Numero * 10,
		})
	}
	sort.Slice(agentes, func(i, j int) bool { return agentes[i].Numero < agentes[j].Numero })
	return agentes
}

func categorias() []string {
	vistas := map[string]bool{}
	var lista []string
	for _, a := range catalogo() {
		if !vistas[a.Categoria] {
			vistas[a.Categoria] = true
			lista = append(lista, a.Categoria)
		}
	}
	return lista
}

var acentos = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c",
	"Á", "a", "À", "a", "Â", "a", "Ã", "a", "É", "e", "Ê", "e", "Í", "i",
	"Ó", "o", "Ô", "o", "Õ", "o", "Ú", "u", "Ç", "c",
)

func normalizar(s string) string { return acentos.Replace(strings.ToLower(s)) }

var reSegredo = regexp.MustCompile(`(?i)\b(token|senha|segredo|api[_-]?key)\s*[:=]\s*\S+`)
var reEmail = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)

func mascararSegredos(s string) string {
	s = reSegredo.ReplaceAllString(s, "$1=•••")
	return reEmail.ReplaceAllString(s, "•••@•••")
}

// buscar filtra por termo (sem acento) e/ou categoria/faixa. Termo vazio = todos.
func buscar(termo, categoria string) []Agente {
	termoN := normalizar(strings.TrimSpace(termo))
	catN := normalizar(strings.TrimSpace(categoria))
	var achados []Agente
	for _, a := range catalogo() {
		if catN != "" && normalizar(a.Categoria) != catN && normalizar(a.Faixa) != catN {
			continue
		}
		if termoN != "" {
			alvo := normalizar(fmt.Sprintf("ara%d %d %s %s %s %s %d", a.Numero, a.Numero, a.Nome, a.Funcao, a.Categoria, a.Linguagem, a.Porta))
			if !strings.Contains(alvo, termoN) {
				continue
			}
		}
		achados = append(achados, a)
	}
	if achados == nil {
		achados = []Agente{}
	}
	return achados
}

func contagemPorCategoria() map[string]int {
	contagem := map[string]int{}
	for _, a := range catalogo() {
		contagem[a.Categoria]++
	}
	return contagem
}

func linhasDemo() []string {
	todos := catalogo()
	linhas := []string{
		"ARA 299 · Central Suprema de Comunicação — hub da família ARA 2xx",
		fmt.Sprintf("Catálogo: %d agentes novos em %d categorias. %s", len(todos), len(categorias()), NotaHonesta),
		"Categorias:",
	}
	contagem := contagemPorCategoria()
	for _, c := range categorias() {
		linhas = append(linhas, fmt.Sprintf("  - %s: %d agentes", c, contagem[c]))
	}
	linhas = append(linhas, "Destaques do fechamento da família:")
	for _, a := range buscar("", "Presença, memória e central") {
		linhas = append(linhas, fmt.Sprintf("  ara%d · %s — %s (%s, porta %d)", a.Numero, a.Nome, a.Funcao, a.Linguagem, a.Porta))
	}
	linhas = append(linhas, "Busque com: ./bin/ara299 buscar comunidade   ·   interface em http://127.0.0.1:2990")
	return linhas
}
