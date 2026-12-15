package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const porta = 6680

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara668", "porta": porta})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		rel, err := Analisar(EntradaDemo())
		if err != nil {
			escreverJSON(w, 500, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, 200, rel)
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err != nil {
			escreverJSON(w, 400, map[string]string{"erro": "corpo ilegível"})
			return
		}
		var e Entrada
		if err := json.Unmarshal(corpo, &e); err != nil {
			var lista []Avaliacao
			if err2 := json.Unmarshal(corpo, &lista); err2 != nil {
				escreverJSON(w, 400, map[string]string{"erro": "JSON inválido"})
				return
			}
			e.Avaliacoes = lista
		}
		rel, err := Analisar(e)
		if err != nil {
			escreverJSON(w, 400, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, 200, rel)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	return mux
}

func Servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 668 · Coletor de Avaliações — placa acesa em http://%s (só local)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
