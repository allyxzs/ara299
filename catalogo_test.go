package main

import (
	"strings"
	"testing"
)

func TestCatalogoCompleto97(t *testing.T) {
	todos := catalogo()
	if len(todos) != 97 {
		t.Fatalf("esperava 97 agentes, veio %d", len(todos))
	}
	porNumero := map[int]Agente{}
	for _, a := range todos {
		if _, repetido := porNumero[a.Numero]; repetido {
			t.Fatalf("número repetido: %d", a.Numero)
		}
		porNumero[a.Numero] = a
		if a.Porta != a.Numero*10 || a.Nome == "" || a.Funcao == "" || a.Categoria == "" {
			t.Fatalf("agente incompleto: %+v", a)
		}
	}
	for _, ausente := range []int{200, 202, 225} {
		if _, existe := porNumero[ausente]; existe {
			t.Fatalf("ara%d já existia e não deveria entrar no catálogo de novos", ausente)
		}
	}
	for n := 288; n <= 299; n++ {
		if _, existe := porNumero[n]; !existe {
			t.Fatalf("faltou ara%d no fechamento", n)
		}
	}
	if porNumero[299].Nome != "Central Suprema de Comunicação" || porNumero[296].Linguagem != "TypeScript" ||
		porNumero[297].Linguagem != "Python" || porNumero[298].Linguagem != "Rust" || porNumero[299].Linguagem != "Go" {
		t.Fatalf("fechamento 296–299 inesperado: %+v %+v", porNumero[296], porNumero[299])
	}
}

func TestBuscaSemAcentoECategoria(t *testing.T) {
	if achados := buscar("patrimonio", ""); len(achados) != 1 || achados[0].Numero != 296 {
		t.Fatalf("busca sem acento falhou: %+v", achados)
	}
	if achados := buscar("cartas", ""); len(achados) == 0 {
		t.Fatal("busca por cartas vazia")
	}
	final := buscar("", "Presença, memória e central")
	if len(final) != 9 { // 291–299
		t.Fatalf("categoria final deveria ter 9, veio %d", len(final))
	}
	if achados := buscar("", "290–299"); len(achados) != 10 {
		t.Fatalf("filtro por faixa 290–299 deveria ter 10, veio %d", len(achados))
	}
	if len(categorias()) != 10 {
		t.Fatalf("esperava 10 categorias, veio %d", len(categorias()))
	}
}

func TestMascaraEGraficoEPagina(t *testing.T) {
	if s := mascararSegredos("token=abc123 pessoa@exemplo.com"); strings.Contains(s, "abc123") || strings.Contains(s, "pessoa@") {
		t.Fatalf("segredo vazou: %s", s)
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 299") {
		t.Fatal("gráfico não determinístico")
	}
	p := pagina()
	if !strings.Contains(p, "Central Suprema") || !strings.Contains(p, "97 agentes novos") || !strings.Contains(p, "não foram tocados") {
		t.Fatal("página sem hub/nota honesta")
	}
	if !strings.Contains(strings.Join(linhasDemo(), "\n"), "97 agentes novos") {
		t.Fatal("demo sem contagem")
	}
}
