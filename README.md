# ARA 501 — Logística & Entregas

![Demonstração do ARA 501](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 501">

**A prancheta do entregador, só que local: rotas, fretes, prazos e o romaneio do dia organizados na sua máquina — sem nuvem e sem fingir que rastreia alguém.**

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5010`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há integração com transportadora, mapa ou GPS — prazos, distâncias e a tabela de frete são os que você digita ou coloca no arquivo JSON.

## O que faz

- **Entregas com prazo e status** — cada entrega tem código, destinatário, bairro, peso, distância, prazo (`AAAA-MM-DD HH:MM`) e status (`pendente`, `em rota` ou `entregue`, com `entregueEm` opcional). Em relação ao instante de referência, o agente classifica: `entregue no prazo`, `entregue com atraso`, `em rota`, `pendente` ou `atrasada`, com o atraso em minutos.
- **Frete pela sua tabela** — `base + peso × R$/kg + distância × R$/km`, com adicional percentual para entrega urgente. A tabela vem do seu arquivo; o agente não inventa preço de mercado.
- **Rota ordenada** — as entregas ainda abertas ordenadas por prazo (desempate: menor distância), com distância acumulada parada a parada.
- **Resumo do dia** — entregues/total e taxa de entrega, abertas, com atraso, frete total, peso total e distância da rota.
- **Interface web** em forma de prancheta de entregador: placa de madeira com prendedor de metal, folha de romaneio, mapa de rotas desenhado com alfinetes numerados e trajeto tracejado, etiquetas de encomenda com código de barras e carimbo de ENTREGUE (o botão carimba a próxima entrega da rota, só na tela), além de calculadora de frete chamando a API local.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte.

## Exemplo conferido (demo)

`./bin/ara501 demo` usa dados fictícios fixos (referência 2026-12-15 12:00, tabela base R$ 12,00 + R$ 2,50/kg + R$ 0,80/km, urgente +50%) e imprime, entre outras linhas:

```text
  E-101 Marina Alves    Centro          2.0 kg   5.0 km · prazo 10:00 · frete R$ 21,00 · entregue no prazo
  E-102 Padaria Trigo   Jardim          8.0 kg  12.0 km · prazo 11:00 · frete R$ 41,60 · entregue com atraso (atraso de 35 min)
  E-103 Carlos Mota     Vila Nova       1.2 kg   3.5 km · prazo 14:00 · frete R$ 26,70 · em rota · URGENTE
  E-105 Ana Beatriz     Alto da Serra   0.8 kg  18.0 km · prazo 09:00 · frete R$ 28,40 · atrasada (atraso de 180 min)
  1. E-105 Ana Beatriz (Alto da Serra) · prazo 2026-12-15 09:00 · 18.0 km · acumulado 18.0 km
Resumo do dia: 6 entregas · 2 entregues (33,3%) · 4 abertas · 2 com atraso
Frete total R$ 212,40 · peso total 31.0 kg · distância da rota 50.5 km
```

![Prancheta do ARA 501](assets/print.png)

![Gráfico gerado pelo próprio ARA 501](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara501 demo                                   # demonstração determinística offline
./bin/ara501 analisar exemplo/entregas.json         # resume sua operação JSON
./bin/ara501 analisar meu.json "2026-12-15 12:00"   # com instante de referência
./bin/ara501 frete 2 5 12 2.5 0.8                   # frete R$ 21,00 pela sua tabela
./bin/ara501 frete 1.2 3.5 12 2.5 0.8 50            # idem, urgente (+50%): R$ 26,70
./bin/ara501 grafico assets/grafico.svg             # regenera o gráfico
./bin/ara501 serve                                  # http://127.0.0.1:5010
./bin/ara501 --version
```

O formato do arquivo está em [`exemplo/entregas.json`](exemplo/entregas.json): `empresa`, `tabela` (`base`, `porKg`, `porKm`, `urgentePct`) e `entregas[]` (`codigo`, `destinatario`, `bairro`, `pesoKg`, `distanciaKm`, `prazo`, `status`, `urgente`, `entregueEm` opcional). As distâncias são as que você informou — o agente não calcula trajeto em mapa.

## Interface web e API JSON

`./bin/ara501 serve` sobe só em localhost (`127.0.0.1:5010`):

| Rota | O que devolve |
|---|---|
| `GET /` | prancheta do entregador com mapa, etiquetas e carimbo |
| `GET /api/health` | `{"ok":true,"agente":"ara501","porta":5010}` |
| `GET /api/demo` | resumo JSON da demo (entregas, rota, totais) |
| `POST /api/analisar` | `{"operacao": {...}, "referencia": "2026-12-15 12:00"}` → resumo |
| `POST /api/frete` | `{"tabela": {...}, "pesoKg": 2, "distanciaKm": 5, "urgente": false}` → `{"frete": 21, "freteFormatado": "R$ 21,00"}` |

## Testes

```bash
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico com diff byte a byte + demo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

Os testes cobrem o frete pela tabela (comum, urgente e entradas inválidas), situações e atrasos da demo, ordem e acumulado da rota, erros de entrada, demo e gráfico determinísticos, formatação em reais e o servidor (`/api/health`, `/api/demo`, `/api/frete`, `/api/analisar`, página). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, gráfico com diff e os comandos `analisar`/`frete`.

## Privacidade

Tudo local: nenhum dado de cliente ou entrega sai da máquina, não há conta, telemetria nem rede externa. O servidor escuta apenas em `127.0.0.1`. Seus arquivos JSON ficam onde você os guardar.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
