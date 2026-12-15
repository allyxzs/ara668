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
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara668" || corpo["porta"] != float64(6680) {
		t.Fatalf("health: %v", corpo)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil || rel.Total != 9 {
		t.Fatalf("demo: %v %+v", err, rel)
	}
}

func TestAnalisarEndpoint(t *testing.T) {
	corpo := `{"avaliacoes":[{"id":"1","fonte":"Google","autor":"Ana","nota":2,"data":"2026-12-14","texto":"demora e comida fria"}]}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var rel Relatorio
	_ = json.Unmarshal(rec.Body.Bytes(), &rel)
	if len(rel.Alertas) != 1 || len(rel.FilaResposta) != 1 {
		t.Fatalf("rel: %+v", rel)
	}
}

func TestAnalisarInvalido(t *testing.T) {
	for _, corpo := range []string{`{quebrado`, `{"avaliacoes":[]}`} {
		rec := httptest.NewRecorder()
		novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s -> %d", corpo, rec.Code)
		}
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Coletor de Avaliações") ||
		!strings.Contains(rec.Body.String(), "estrelas") {
		t.Fatalf("página: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != 404 {
		t.Fatalf("404 esperado, veio %d", rec.Code)
	}
}
