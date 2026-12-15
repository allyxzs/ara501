package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara501" || health["porta"] != float64(5010) {
		t.Fatalf("health: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	if resumo.FreteTotal != 212.4 || resumo.Entregues != 2 || len(resumo.Rota) != 4 {
		t.Fatalf("resumo demo: %+v", resumo)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	pagina := string(corpo)
	for _, trecho := range []string{"Romaneio do dia", "prancheta", "ENTREGUE", "Mapa da rota", "etiqueta"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestAPIFreteEAnalisar(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/frete", "application/json",
		strings.NewReader(`{"tabela":{"base":12,"porKg":2.5,"porKm":0.8,"urgentePct":50},"pesoKg":1.2,"distanciaKm":3.5,"urgente":true}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("frete: %v %v", resp, err)
	}
	var r map[string]any
	json.NewDecoder(resp.Body).Decode(&r)
	if r["frete"] != 26.7 || r["freteFormatado"] != "R$ 26,70" {
		t.Fatalf("frete: %v", r)
	}

	resp, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"operacao":{"empresa":"Teste","tabela":{"base":10,"porKg":1,"porKm":1,"urgentePct":0},"entregas":[{"codigo":"T-1","destinatario":"Alguém","bairro":"Centro","pesoKg":1,"distanciaKm":2,"prazo":"2026-12-15 09:00","status":"pendente"}]},"referencia":"2026-12-15 12:00"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("analisar: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	if resumo.Atrasadas != 1 || resumo.Entregas[0].AtrasoMin != 180 || resumo.FreteTotal != 13 {
		t.Fatalf("analisar: %+v", resumo)
	}
}
