package main

import (
	"encoding/json"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara299", "porta": 2990})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{
			"total": len(catalogo()), "categorias": categorias(),
			"contagemPorCategoria": contagemPorCategoria(), "nota": NotaHonesta,
			"linhas": linhasDemo(),
		})
	})
	mux.HandleFunc("/api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"total": len(catalogo()), "nota": NotaHonesta, "agentes": catalogo()})
	})
	mux.HandleFunc("/api/buscar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, 405, map[string]string{"erro": "use POST"})
			return
		}
		var entrada struct {
			Termo     string `json:"termo"`
			Categoria string `json:"categoria"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000)).Decode(&entrada); err != nil {
			escreverJSON(w, 400, map[string]string{"erro": "JSON inválido"})
			return
		}
		achados := buscar(entrada.Termo, entrada.Categoria)
		escreverJSON(w, 200, map[string]any{
			"termo": mascararSegredos(entrada.Termo), "categoria": entrada.Categoria,
			"total": len(achados), "agentes": achados,
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, 404, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagina()))
	})
	return mux
}
