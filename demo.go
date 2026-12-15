package main

import (
	"fmt"
	"strings"
)

// Dados fictícios e fixos da demo (offline, determinística).
const ReferenciaDemo = "2026-12-15 12:00"

func OperacaoDemo() Operacao {
	return Operacao{
		Empresa: "Entregas de exemplo",
		Tabela:  TabelaFrete{Base: 12, PorKg: 2.5, PorKm: 0.8, UrgentePct: 50},
		Entregas: []Entrega{
			{Codigo: "E-101", Destinatario: "Marina Alves", Bairro: "Centro", PesoKg: 2, DistanciaKm: 5, Prazo: "2026-12-15 10:00", Status: "entregue", EntregueEm: "2026-12-15 09:40"},
			{Codigo: "E-102", Destinatario: "Padaria Trigo", Bairro: "Jardim", PesoKg: 8, DistanciaKm: 12, Prazo: "2026-12-15 11:00", Status: "entregue", EntregueEm: "2026-12-15 11:35"},
			{Codigo: "E-103", Destinatario: "Carlos Mota", Bairro: "Vila Nova", PesoKg: 1.2, DistanciaKm: 3.5, Prazo: "2026-12-15 14:00", Status: "em rota", Urgente: true},
			{Codigo: "E-104", Destinatario: "Loja Flor", Bairro: "Centro", PesoKg: 4, DistanciaKm: 7, Prazo: "2026-12-15 16:30", Status: "pendente"},
			{Codigo: "E-105", Destinatario: "Ana Beatriz", Bairro: "Alto da Serra", PesoKg: 0.8, DistanciaKm: 18, Prazo: "2026-12-15 09:00", Status: "pendente"},
			{Codigo: "E-106", Destinatario: "Oficina do Rui", Bairro: "Distrito", PesoKg: 15, DistanciaKm: 22, Prazo: "2026-12-16 09:00", Status: "pendente"},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(OperacaoDemo(), ReferenciaDemo)
	s := "ARA 501 — Logística & Entregas (demo local, dados fictícios)\n"
	s += fmt.Sprintf("%s · referência %s · tabela do usuário: base %s + %s/kg + %s/km, urgente +%s%%\n",
		r.Empresa, ReferenciaDemo, BRL(12), BRL(2.5), BRL(0.8), "50")
	s += "Entregas do dia:\n"
	for _, e := range r.Entregas {
		urgente := ""
		if e.Urgente {
			urgente = " · URGENTE"
		}
		s += fmt.Sprintf("  %s %-15s %-13s %5.1f kg %5.1f km · prazo %s · frete %s · %s%s",
			e.Codigo, e.Destinatario, e.Bairro, e.PesoKg, e.DistanciaKm, e.Prazo[11:], BRL(e.Frete), e.Situacao, urgente)
		if e.AtrasoMin > 0 {
			s += fmt.Sprintf(" (atraso de %d min)", e.AtrasoMin)
		}
		s += "\n"
	}
	s += "Rota ordenada (abertas, por prazo):\n"
	for _, p := range r.Rota {
		s += fmt.Sprintf("  %d. %s %s (%s) · prazo %s · %.1f km · acumulado %.1f km\n",
			p.Ordem, p.Codigo, p.Destinatario, p.Bairro, p.Prazo, p.DistanciaKm, p.AcumuladoKm)
	}
	s += fmt.Sprintf("Resumo do dia: %d entregas · %d entregues (%s%%) · %d abertas · %d com atraso\n",
		r.Total, r.Entregues, strings.Replace(fmt.Sprintf("%.1f", r.TaxaEntrega), ".", ",", 1), r.Pendentes, r.Atrasadas)
	s += fmt.Sprintf("Frete total %s · peso total %.1f kg · distância da rota %.1f km\n",
		BRL(r.FreteTotal), r.PesoTotalKg, r.DistanciaRotaKm)
	s += "Observação: " + Observacao + "\n"
	return s
}
