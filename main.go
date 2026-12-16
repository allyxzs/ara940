package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 940 — Benchmarks de IA (pista de atletismo)
Modelos comparados com testes honestos e abertos: bateria de tarefas de
brinquedo executada localmente por estratégias de regras/heurísticas
ROTULADAS (não são LLMs), com intervalo de confiança de 95% (Wilson),
conjunto público × reserva e alertas de contaminação e cherry-picking.
Latência e custo são simulados por fórmula. Nada sai desta máquina.

Uso:
  ./bin/ara940 demo                  bateria fictícia (6 estratégias, 80 itens)
  ./bin/ara940 avaliar arquivo.json  roda a bateria do arquivo (JSON)
  ./bin/ara940 grafico [arquivo]     pista SVG da demo (padrão: stdout)
  ./bin/ara940 serve [--porta N]     pista web em 127.0.0.1:9400
  ./bin/ara940 --version             versão
  ./bin/ara940 --help                esta ajuda

Formato da bateria (veja exemplo/bateria.json):
  {"titulo":"...","semente":940,"itens_por_categoria":20,
   "modelos":[{"nome":"Regra Exata","estrategia":"exata",
               "latencia_base_ms":12,"custo_por_item":0.004,
               "relata_apenas":["texto"]}]}
  estratégias: exata, heuristica, aproximada, memorizador, chute
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara940", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "avaliar":
		if len(args) < 2 {
			return fmt.Errorf("uso: avaliar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Avaliar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
