// ARA 501 — Logística & Entregas. Núcleo local e determinístico: organiza
// entregas com prazo e status, calcula o frete pela tabela informada pelo
// próprio usuário (base + peso + distância, com adicional de urgência),
// ordena a rota do dia e resume atrasos. Não rastreia ninguém, não consulta
// mapa nem transportadora — os dados são os que você digita ou coloca no JSON.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// TabelaFrete é a tabela do próprio usuário: nenhum valor vem de fora.
type TabelaFrete struct {
	Base       float64 `json:"base"`       // R$ fixos por entrega
	PorKg      float64 `json:"porKg"`      // R$ por kg
	PorKm      float64 `json:"porKm"`      // R$ por km
	UrgentePct float64 `json:"urgentePct"` // adicional % para entrega urgente
}

type Entrega struct {
	Codigo       string  `json:"codigo"`
	Destinatario string  `json:"destinatario"`
	Bairro       string  `json:"bairro"`
	PesoKg       float64 `json:"pesoKg"`
	DistanciaKm  float64 `json:"distanciaKm"`
	Prazo        string  `json:"prazo"`  // "AAAA-MM-DD HH:MM"
	Status       string  `json:"status"` // pendente | em rota | entregue
	Urgente      bool    `json:"urgente"`
	EntregueEm   string  `json:"entregueEm,omitempty"` // "AAAA-MM-DD HH:MM"
}

type Operacao struct {
	Empresa  string      `json:"empresa"`
	Tabela   TabelaFrete `json:"tabela"`
	Entregas []Entrega   `json:"entregas"`
}

type EntregaAvaliada struct {
	Entrega
	Frete     float64 `json:"frete"`
	Situacao  string  `json:"situacao"`  // entregue no prazo | entregue com atraso | em rota | pendente | atrasada
	AtrasoMin int     `json:"atrasoMin"` // minutos além do prazo (0 se no prazo)
}

type Parada struct {
	Ordem        int     `json:"ordem"`
	Codigo       string  `json:"codigo"`
	Destinatario string  `json:"destinatario"`
	Bairro       string  `json:"bairro"`
	Prazo        string  `json:"prazo"`
	DistanciaKm  float64 `json:"distanciaKm"`
	AcumuladoKm  float64 `json:"acumuladoKm"`
}

type Resumo struct {
	Empresa         string            `json:"empresa"`
	Referencia      string            `json:"referencia"`
	Entregas        []EntregaAvaliada `json:"entregas"`
	Rota            []Parada          `json:"rota"`
	Total           int               `json:"total"`
	Entregues       int               `json:"entregues"`
	Pendentes       int               `json:"pendentes"`   // pendente + em rota
	Atrasadas       int               `json:"atrasadas"`   // atrasada + entregue com atraso
	TaxaEntrega     float64           `json:"taxaEntrega"` // percentual 0..100
	FreteTotal      float64           `json:"freteTotal"`
	PesoTotalKg     float64           `json:"pesoTotalKg"`
	DistanciaRotaKm float64           `json:"distanciaRotaKm"`
	Observacao      string            `json:"observacao"`
}

const Observacao = "Organização local apenas: prazos, distâncias e a tabela de frete são os que você informou. Não há rastreio em tempo real nem consulta a transportadora ou mapa."

const formatoDataHora = "2006-01-02 15:04"

// CalcularFrete aplica a tabela do usuário: base + peso·porKg +
// distância·porKm, com adicional percentual se urgente.
func CalcularFrete(t TabelaFrete, pesoKg, distanciaKm float64, urgente bool) (float64, error) {
	if pesoKg < 0 || distanciaKm < 0 {
		return 0, fmt.Errorf("peso e distância não podem ser negativos")
	}
	if t.Base < 0 || t.PorKg < 0 || t.PorKm < 0 || t.UrgentePct < 0 {
		return 0, fmt.Errorf("a tabela de frete não pode ter valores negativos")
	}
	valor := t.Base + pesoKg*t.PorKg + distanciaKm*t.PorKm
	if urgente {
		valor *= 1 + t.UrgentePct/100
	}
	return round2(valor), nil
}

func avaliarEntrega(t TabelaFrete, e Entrega, ref time.Time) (EntregaAvaliada, error) {
	prazo, err := time.Parse(formatoDataHora, e.Prazo)
	if err != nil {
		return EntregaAvaliada{}, fmt.Errorf("prazo inválido na entrega %s: %q (use AAAA-MM-DD HH:MM)", e.Codigo, e.Prazo)
	}
	frete, err := CalcularFrete(t, e.PesoKg, e.DistanciaKm, e.Urgente)
	if err != nil {
		return EntregaAvaliada{}, fmt.Errorf("entrega %s: %w", e.Codigo, err)
	}
	a := EntregaAvaliada{Entrega: e, Frete: frete}
	switch strings.ToLower(strings.TrimSpace(e.Status)) {
	case "entregue":
		entregueEm := ref
		if e.EntregueEm != "" {
			entregueEm, err = time.Parse(formatoDataHora, e.EntregueEm)
			if err != nil {
				return EntregaAvaliada{}, fmt.Errorf("entregueEm inválido na entrega %s: %q", e.Codigo, e.EntregueEm)
			}
		}
		if entregueEm.After(prazo) {
			a.Situacao = "entregue com atraso"
			a.AtrasoMin = int(entregueEm.Sub(prazo).Minutes())
		} else {
			a.Situacao = "entregue no prazo"
		}
	case "em rota":
		a.Situacao = "em rota"
		if ref.After(prazo) {
			a.Situacao = "atrasada"
			a.AtrasoMin = int(ref.Sub(prazo).Minutes())
		}
	case "pendente", "":
		a.Situacao = "pendente"
		if ref.After(prazo) {
			a.Situacao = "atrasada"
			a.AtrasoMin = int(ref.Sub(prazo).Minutes())
		}
	default:
		return EntregaAvaliada{}, fmt.Errorf("status desconhecido na entrega %s: %q (use pendente, em rota ou entregue)", e.Codigo, e.Status)
	}
	return a, nil
}

// Analisar resume a operação em relação ao instante de referência
// ("AAAA-MM-DD HH:MM") e monta a rota ordenada das entregas ainda abertas,
// por prazo (desempate: menor distância, depois código).
func Analisar(op Operacao, referencia string) (Resumo, error) {
	ref, err := time.Parse(formatoDataHora, referencia)
	if err != nil {
		return Resumo{}, fmt.Errorf("referência inválida %q (use AAAA-MM-DD HH:MM)", referencia)
	}
	r := Resumo{Empresa: op.Empresa, Referencia: referencia, Observacao: Observacao}
	var abertas []EntregaAvaliada
	for _, e := range op.Entregas {
		a, err := avaliarEntrega(op.Tabela, e, ref)
		if err != nil {
			return Resumo{}, err
		}
		r.Entregas = append(r.Entregas, a)
		r.FreteTotal += a.Frete
		r.PesoTotalKg += a.PesoKg
		if a.Situacao == "entregue no prazo" || a.Situacao == "entregue com atraso" {
			r.Entregues++
		} else {
			abertas = append(abertas, a)
		}
		if a.Situacao == "atrasada" || a.Situacao == "entregue com atraso" {
			r.Atrasadas++
		}
	}
	r.Total = len(r.Entregas)
	r.Pendentes = len(abertas)
	if r.Total > 0 {
		r.TaxaEntrega = round1(float64(r.Entregues) / float64(r.Total) * 100)
	}
	r.FreteTotal = round2(r.FreteTotal)
	r.PesoTotalKg = round1(r.PesoTotalKg)

	sort.Slice(abertas, func(i, j int) bool {
		if abertas[i].Prazo != abertas[j].Prazo {
			return abertas[i].Prazo < abertas[j].Prazo
		}
		if abertas[i].DistanciaKm != abertas[j].DistanciaKm {
			return abertas[i].DistanciaKm < abertas[j].DistanciaKm
		}
		return abertas[i].Codigo < abertas[j].Codigo
	})
	acumulado := 0.0
	for i, a := range abertas {
		acumulado += a.DistanciaKm
		r.Rota = append(r.Rota, Parada{
			Ordem: i + 1, Codigo: a.Codigo, Destinatario: a.Destinatario,
			Bairro: a.Bairro, Prazo: a.Prazo, DistanciaKm: a.DistanciaKm,
			AcumuladoKm: round1(acumulado),
		})
	}
	r.DistanciaRotaKm = round1(acumulado)
	return r, nil
}

func LerOperacao(dados []byte) (Operacao, error) {
	var op Operacao
	if err := json.Unmarshal(dados, &op); err != nil {
		return op, fmt.Errorf("JSON inválido: %w", err)
	}
	return op, nil
}

// BRL formata um valor em reais no padrão pt-BR (R$ 1.234,56).
func BRL(v float64) string {
	sinal := ""
	if v < 0 {
		sinal, v = "-", -v
	}
	inteiro := int64(v)
	centavos := int64(math.Round((v - float64(inteiro)) * 100))
	if centavos == 100 {
		inteiro, centavos = inteiro+1, 0
	}
	digitos := fmt.Sprintf("%d", inteiro)
	var partes []string
	for len(digitos) > 3 {
		partes = append([]string{digitos[len(digitos)-3:]}, partes...)
		digitos = digitos[:len(digitos)-3]
	}
	partes = append([]string{digitos}, partes...)
	return fmt.Sprintf("%sR$ %s,%02d", sinal, strings.Join(partes, "."), centavos)
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
