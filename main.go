package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func imprimirBusca(termo, categoria string) {
	achados := buscar(termo, categoria)
	fmt.Printf("Busca %q categoria %q: %d agente(s)\n", mascararSegredos(termo), categoria, len(achados))
	for _, a := range achados {
		fmt.Printf("  ara%d · %s — %s [%s · %s · porta %d]\n", a.Numero, a.Nome, a.Funcao, a.Categoria, a.Linguagem, a.Porta)
	}
}

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara299 1.0.0")
	case "demo":
		fmt.Println(strings.Join(linhasDemo(), "\n"))
	case "catalogo":
		imprimirBusca("", "")
		fmt.Println(NotaHonesta)
	case "buscar":
		if len(args) >= 3 && args[1] == "--arquivo" {
			conteudo, err := os.ReadFile(args[2])
			if err != nil {
				fmt.Fprintln(os.Stderr, "erro ao ler arquivo:", err)
				os.Exit(1)
			}
			var entrada struct {
				Termo     string `json:"termo"`
				Categoria string `json:"categoria"`
			}
			if err := json.Unmarshal(conteudo, &entrada); err != nil {
				fmt.Fprintln(os.Stderr, "erro: JSON inválido:", err)
				os.Exit(1)
			}
			imprimirBusca(entrada.Termo, entrada.Categoria)
			return
		}
		imprimirBusca(strings.Join(args[1:], " "), "")
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao escrever gráfico:", err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fmt.Println("ARA 299 em http://127.0.0.1:2990 (só nesta máquina)")
		if err := http.ListenAndServe("127.0.0.1:2990", novoMux()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("ARA 299 · Central Suprema de Comunicação\nuso: ara299 demo | catalogo | buscar <termo> | buscar --arquivo exemplo/busca.json | grafico [saida.svg] | serve | --version")
		if cmd != "" {
			os.Exit(2)
		}
	}
}
