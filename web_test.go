package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	mux := novoMux()
	pegar := func(caminho string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, caminho, nil))
		return rec
	}
	rec := pegar("/api/health")
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil || health["agente"] != "ara299" || health["porta"] != float64(2990) {
		t.Fatalf("health inesperado: %s", rec.Body.String())
	}
	if rec := pegar("/api/demo"); !strings.Contains(rec.Body.String(), `"total":97`) {
		t.Fatalf("demo inesperada: %s", rec.Body.String())
	}
	if rec := pegar("/api/catalogo"); !strings.Contains(rec.Body.String(), "Central Suprema de Comunicação") {
		t.Fatal("catálogo sem o 299")
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/buscar", strings.NewReader(`{"termo":"patrimonio","categoria":""}`)))
	if !strings.Contains(rec.Body.String(), `"numero":296`) {
		t.Fatalf("POST buscar inesperado: %s", rec.Body.String())
	}
	if rec := pegar("/"); !strings.Contains(rec.Body.String(), "Central Suprema") {
		t.Fatal("página não servida")
	}
}
