package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara940" || corpo["porta"] != float64(9400) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status %d", rec.Code)
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.TotalItens != 80 || len(r.Modelos) != 6 || r.Podio[0] != "Regra Exata" {
		t.Fatalf("demo API inesperada: %+v", r.Podio)
	}
}

func TestAvaliarAPI(t *testing.T) {
	corpo := `{"semente":7,"itens_por_categoria":10,"modelos":[` +
		`{"nome":"Exata","estrategia":"exata","latencia_base_ms":10},` +
		`{"nome":"Memo","estrategia":"memorizador","latencia_base_ms":2}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader(corpo))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("avaliar status %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.TotalItens != 40 || r.Modelos[0].Nome != "Exata" || r.Modelos[0].Acuracia != 1 {
		t.Fatalf("avaliar inesperado: %+v", r.Modelos)
	}
}

func TestAvaliarAPIErros(t *testing.T) {
	for _, corpo := range []string{`{invalido`, `{"modelos":[]}`,
		`{"modelos":[{"nome":"X","estrategia":"magica"}]}`} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader(corpo))
		novoHandler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("corpo %s: status %d, esperado 400", corpo, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/avaliar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/avaliar: status %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"ARA 940", "pista", "cronometro", "podio",
		"não são LLMs", "/api/demo", "/api/avaliar"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: status %d", rec.Code)
	}
}
