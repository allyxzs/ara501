// ARA 501 — Logística & Entregas: rotas, fretes, prazos e acompanhamento
// local de entregas, com a tabela de frete informada pelo usuário.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 501 — Logística & Entregas (local e privado)
Uso:
  ara501 demo                     demonstração determinística offline
  ara501 analisar arquivo.json ["AAAA-MM-DD HH:MM"]
                                  resume uma operação JSON (exemplo/entregas.json)
  ara501 frete <pesoKg> <km> <base> <porKg> <porKm> [urgentePct]
                                  frete pela sua tabela (urgentePct aplica o adicional)
  ara501 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara501 serve                    interface web em http://127.0.0.1:5010
  ara501 --version | --help
Sem rastreio em tempo real: prazos, distâncias e tabela são os que você informar.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara501", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "frete":
		if len(args) < 6 {
			falhar(fmt.Errorf("uso: ara501 frete <pesoKg> <km> <base> <porKg> <porKm> [urgentePct]"))
		}
		nums := make([]float64, 0, 6)
		for _, a := range args[1:] {
			n, err := strconv.ParseFloat(strings.Replace(a, ",", ".", 1), 64)
			if err != nil {
				falhar(fmt.Errorf("%q não é número", a))
			}
			nums = append(nums, n)
		}
		tabela := TabelaFrete{Base: nums[2], PorKg: nums[3], PorKm: nums[4]}
		urgente := len(nums) > 5
		if urgente {
			tabela.UrgentePct = nums[5]
		}
		valor, err := CalcularFrete(tabela, nums[0], nums[1], urgente)
		if err != nil {
			falhar(err)
		}
		extra := ""
		if urgente {
			extra = fmt.Sprintf(" (com adicional urgente de %g%%)", tabela.UrgentePct)
		}
		fmt.Printf("Frete %s para %.1f kg em %.1f km pela sua tabela%s\n", BRL(valor), nums[0], nums[1], extra)
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara501 analisar arquivo.json [\"AAAA-MM-DD HH:MM\"]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		op, err := LerOperacao(dados)
		if err != nil {
			falhar(err)
		}
		ref := ReferenciaDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Analisar(op, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 501 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
