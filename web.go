package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 9400

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(valor)
}

func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota desconhecida"})
			return
		}
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara940", "nome": "Benchmarks de IA",
			"porta": portaPadrao, "simulacao": true,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		resultado, err := Avaliar(EntradaDemo())
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "não consegui ler o corpo"})
			return
		}
		var entrada Entrada
		if err := json.Unmarshal(corpo, &entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		resultado, err := Avaliar(entrada)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 940 — pista de benchmarks em http://%s (só nesta máquina)\n", endereco)
	fmt.Println(avisoSimulacao)
	return http.ListenAndServe(endereco, novoHandler())
}
