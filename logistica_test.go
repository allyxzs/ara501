package main

import (
	"strings"
	"testing"
)

func TestFretePelaTabelaDoUsuario(t *testing.T) {
	tabela := TabelaFrete{Base: 12, PorKg: 2.5, PorKm: 0.8, UrgentePct: 50}
	valor, err := CalcularFrete(tabela, 2, 5, false)
	if err != nil || valor != 21 {
		t.Fatalf("frete comum=%v,%v; esperado 21", valor, err)
	}
	urgente, err := CalcularFrete(tabela, 1.2, 3.5, true)
	if err != nil || urgente != 26.7 {
		t.Fatalf("frete urgente=%v,%v; esperado 26.7", urgente, err)
	}
	if _, err := CalcularFrete(tabela, -1, 5, false); err == nil {
		t.Fatal("peso negativo deveria dar erro")
	}
	if _, err := CalcularFrete(TabelaFrete{Base: -1}, 1, 1, false); err == nil {
		t.Fatal("tabela negativa deveria dar erro")
	}
}

func TestAnaliseDemo(t *testing.T) {
	r, err := Analisar(OperacaoDemo(), ReferenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 6 || r.Entregues != 2 || r.Pendentes != 4 || r.Atrasadas != 2 {
		t.Fatalf("contagens: %+v", r)
	}
	if r.TaxaEntrega != 33.3 || r.FreteTotal != 212.4 || r.PesoTotalKg != 31 || r.DistanciaRotaKm != 50.5 {
		t.Fatalf("totais: taxa=%v frete=%v peso=%v rota=%v", r.TaxaEntrega, r.FreteTotal, r.PesoTotalKg, r.DistanciaRotaKm)
	}
	situacoes := map[string]string{}
	atrasos := map[string]int{}
	for _, e := range r.Entregas {
		situacoes[e.Codigo] = e.Situacao
		atrasos[e.Codigo] = e.AtrasoMin
	}
	esperadas := map[string]string{
		"E-101": "entregue no prazo", "E-102": "entregue com atraso",
		"E-103": "em rota", "E-104": "pendente", "E-105": "atrasada", "E-106": "pendente",
	}
	for cod, esp := range esperadas {
		if situacoes[cod] != esp {
			t.Fatalf("%s: situação %q, esperada %q", cod, situacoes[cod], esp)
		}
	}
	if atrasos["E-102"] != 35 || atrasos["E-105"] != 180 {
		t.Fatalf("atrasos: %v", atrasos)
	}
}

func TestRotaOrdenadaPorPrazo(t *testing.T) {
	r, err := Analisar(OperacaoDemo(), ReferenciaDemo)
	if err != nil {
		t.Fatal(err)
	}
	ordem := []string{"E-105", "E-103", "E-104", "E-106"}
	if len(r.Rota) != len(ordem) {
		t.Fatalf("rota com %d paradas", len(r.Rota))
	}
	for i, cod := range ordem {
		if r.Rota[i].Codigo != cod || r.Rota[i].Ordem != i+1 {
			t.Fatalf("parada %d: %+v, esperada %s", i, r.Rota[i], cod)
		}
	}
	if r.Rota[3].AcumuladoKm != 50.5 {
		t.Fatalf("acumulado final=%v", r.Rota[3].AcumuladoKm)
	}
}

func TestErrosDeEntrada(t *testing.T) {
	op := OperacaoDemo()
	op.Entregas[0].Status = "voando"
	if _, err := Analisar(op, ReferenciaDemo); err == nil {
		t.Fatal("status desconhecido deveria dar erro")
	}
	op = OperacaoDemo()
	op.Entregas[0].Prazo = "amanhã"
	if _, err := Analisar(op, ReferenciaDemo); err == nil {
		t.Fatal("prazo inválido deveria dar erro")
	}
	if _, err := Analisar(OperacaoDemo(), "15/12/2026"); err == nil {
		t.Fatal("referência inválida deveria dar erro")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"Frete total R$ 212,40", "2 entregues (33,3%)", "atraso de 180 min", "1. E-105", "não há rastreio"} {
		if !strings.Contains(strings.ToLower(a), strings.ToLower(trecho)) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "E-106") || !strings.Contains(g, "R$ 212,40") {
		t.Fatal("gráfico inesperado")
	}
}

func TestBRL(t *testing.T) {
	if BRL(212.4) != "R$ 212,40" || BRL(1234.56) != "R$ 1.234,56" || BRL(0.8) != "R$ 0,80" {
		t.Fatalf("BRL: %s %s %s", BRL(212.4), BRL(1234.56), BRL(0.8))
	}
}
