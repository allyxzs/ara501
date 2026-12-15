package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, o frete de cada entrega da
// demo (cor pela situação) e o resumo do dia.
func GraficoSVG() string {
	r, _ := Analisar(OperacaoDemo(), ReferenciaDemo)
	maior := 0.0
	for _, e := range r.Entregas {
		if e.Frete > maior {
			maior = e.Frete
		}
	}
	curtas := map[string]string{
		"entregue no prazo":   "entregue",
		"entregue com atraso": "c/ atraso",
		"em rota":             "em rota",
		"pendente":            "pendente",
		"atrasada":            "atrasada",
	}
	cores := map[string]string{
		"entregue no prazo":   "#2e7d5b",
		"entregue com atraso": "#c26d1b",
		"em rota":             "#b58900",
		"pendente":            "#38618c",
		"atrasada":            "#b03a2e",
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Fretes e situações das entregas da demo do ARA 501">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f4ecd9"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#3d2c17">ARA 501 — Logística &amp; Entregas</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#7a6547">Frete por entrega (tabela do usuário) · cor = situação · dados fictícios da demo</text>` + "\n")
	y := 104
	for _, e := range r.Entregas {
		largura := int(e.Frete / maior * 380)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#3d2c17">%s · %s</text>`+"\n", y+14, e.Codigo, e.Destinatario)
		fmt.Fprintf(&b, `<rect x="270" y="%d" width="380" height="16" rx="4" fill="#e7dcc0"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="270" y="%d" width="%d" height="16" rx="4" fill="%s"/>`+"\n", y, largura, cores[e.Situacao])
		fmt.Fprintf(&b, `<text x="662" y="%d" font-family="Georgia,serif" font-size="13" fill="%s">%s · %s</text>`+"\n", y+14, cores[e.Situacao], BRL(e.Frete), curtas[e.Situacao])
		y += 38
	}
	y += 10
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="16" fill="#3d2c17">Resumo do dia: %d entregues de %d (%.1f%%) · %d com atraso · frete total %s · rota de %.1f km</text>`+"\n",
		y, r.Entregues, r.Total, r.TaxaEntrega, r.Atrasadas, BRL(r.FreteTotal), r.DistanciaRotaKm)
	b.WriteString(`<text x="40" y="440" font-family="Georgia,serif" font-size="12" fill="#8a7a5c">Sem rastreio nem mapa externo. Gráfico gerado pelo próprio ARA 501 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
