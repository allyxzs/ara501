package main

import (
	"encoding/json"
	"net/http"
)

const Porta = 5010

func NovoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara501", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resumo, _ := Analisar(OperacaoDemo(), ReferenciaDemo)
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Operacao   Operacao `json:"operacao"`
			Referencia string   `json:"referencia"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		if corpo.Referencia == "" {
			corpo.Referencia = ReferenciaDemo
		}
		resumo, err := Analisar(corpo.Operacao, corpo.Referencia)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/frete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Tabela      TabelaFrete `json:"tabela"`
			PesoKg      float64     `json:"pesoKg"`
			DistanciaKm float64     `json:"distanciaKm"`
			Urgente     bool        `json:"urgente"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		valor, err := CalcularFrete(corpo.Tabela, corpo.PesoKg, corpo.DistanciaKm, corpo.Urgente)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, map[string]any{"frete": valor, "freteFormatado": BRL(valor)})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) { escreverJSONStatus(w, http.StatusOK, v) }

func escreverJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
