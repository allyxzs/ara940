package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ARA 940 — Benchmarks de IA: modelos comparados com testes honestos e abertos.
//
// HONESTIDADE DO NÚCLEO: aqui NÃO há nenhum LLM nem modelo de verdade.
// Cada "modelo" é uma estratégia de regras/heurísticas rotulada (exata,
// heurística, aproximada, memorizador, chute) executada localmente sobre
// uma bateria de tarefas de brinquedo gerada de forma determinística a
// partir de uma semente. Latência e custo são simulados por fórmula
// declarada. O objetivo é ensinar a ler benchmark: intervalo de confiança,
// conjunto público × reserva (contaminação), subconjunto relatado
// (cherry-picking) e empate técnico — não medir IA real.

const avisoSimulacao = "SIMULAÇÃO ROTULADA: estratégias de regras/heurísticas locais, não são LLMs; " +
	"latência e custo são simulados por fórmula; nada sai desta máquina."

var categoriasValidas = []string{"aritmetica", "logica", "texto", "extracao"}

var estrategiasValidas = map[string]string{
	"exata":       "regra exata (resolve cada tarefa pela regra completa)",
	"heuristica":  "heurística enxuta (atalhos que erram nos casos difíceis)",
	"aproximada":  "aproximadora veloz (arredonda e lê só parte do enunciado)",
	"memorizador": "memorizador do gabarito (perfeito no público, fraco na reserva)",
	"chute":       "chute frequente (resposta mais comum, sem resolver)",
}

// Entrada é o arquivo JSON do comando `avaliar` (veja exemplo/bateria.json).
type Entrada struct {
	Titulo            string   `json:"titulo"`
	Semente           int64    `json:"semente"`
	ItensPorCategoria int      `json:"itens_por_categoria"`
	Modelos           []Modelo `json:"modelos"`
}

// Modelo é um competidor: uma estratégia rotulada + latência/custo simulados.
// RelataApenas, quando preenchido, simula cherry-picking: o competidor só
// divulga aquelas categorias — o ranking honesto usa sempre a bateria inteira.
type Modelo struct {
	Nome           string   `json:"nome"`
	Estrategia     string   `json:"estrategia"`
	LatenciaBaseMs float64  `json:"latencia_base_ms"`
	CustoPorItem   float64  `json:"custo_por_item"`
	RelataApenas   []string `json:"relata_apenas,omitempty"`
}

// item é uma tarefa de brinquedo com os campos estruturados que os
// resolvedores usam (o enunciado é a versão legível dos mesmos dados).
type item struct {
	ID        string
	Categoria string
	Conjunto  string // "publico" (gabarito conhecido) ou "reserva" (held-out)
	Enunciado string
	Resposta  string
	a, b      int
	op        string
	seq       []int
	texto     string
	primeiro  string // primeiro número do enunciado (isca da extração)
}

// gerador é um LCG próprio: mesma semente, mesma bateria, byte a byte.
type gerador struct{ estado uint64 }

func novoGerador(semente int64) *gerador {
	return &gerador{estado: uint64(semente)*2654435761 + 1442695040888963407}
}

func (g *gerador) proximo(n int) int {
	g.estado = g.estado*6364136223846793005 + 1442695040888963407
	return int((g.estado >> 33) % uint64(n))
}

var frasesPositivas = []string{
	"o atendimento foi otimo e rapido", "produto excelente, recomendo demais",
	"fiquei muito feliz com a entrega", "qualidade perfeita e preco justo",
	"experiencia maravilhosa do inicio ao fim",
}
var frasesNegativas = []string{
	"o atendimento foi pessimo e lento", "produto horrivel, nao recomendo",
	"fiquei muito triste com a entrega", "qualidade terrivel e preco abusivo",
	"experiencia frustrante do inicio ao fim",
}

// gerarBateria monta itensPorCategoria tarefas por categoria, alternando
// conjunto público e reserva, tudo derivado da semente.
func gerarBateria(semente int64, porCategoria int) []item {
	g := novoGerador(semente)
	var itens []item
	for _, cat := range categoriasValidas {
		for i := 0; i < porCategoria; i++ {
			// Blocos de 2: público e reserva recebem os mesmos subtipos de
			// tarefa (o subtipo alterna a cada item) — sem isso, o desenho
			// confundiria dificuldade com contaminação.
			conjunto := "publico"
			if (i/2)%2 == 1 {
				conjunto = "reserva"
			}
			it := item{
				ID:        fmt.Sprintf("%s-%02d", cat[:4], i+1),
				Categoria: cat, Conjunto: conjunto,
			}
			switch cat {
			case "aritmetica":
				it.a = 12 + g.proximo(87)
				it.b = 3 + g.proximo(47)
				it.op = []string{"+", "-", "*"}[g.proximo(3)]
				it.Enunciado = fmt.Sprintf("quanto é %d %s %d?", it.a, it.op, it.b)
			case "logica":
				if i%2 == 0 { // progressão aritmética
					inicio, passo := 2+g.proximo(20), 2+g.proximo(9)
					for k := 0; k < 4; k++ {
						it.seq = append(it.seq, inicio+k*passo)
					}
				} else { // progressão geométrica (a heurística tropeça)
					inicio := 2 + g.proximo(5)
					razao := 2 + g.proximo(2)
					v := inicio
					for k := 0; k < 4; k++ {
						it.seq = append(it.seq, v)
						v *= razao
					}
				}
				partes := make([]string, len(it.seq))
				for k, v := range it.seq {
					partes[k] = strconv.Itoa(v)
				}
				it.Enunciado = "próximo número da sequência: " + strings.Join(partes, ", ") + ", ?"
			case "texto":
				if i%2 == 0 { // sentimento por palavra-chave
					if g.proximo(2) == 0 {
						it.texto = frasesPositivas[g.proximo(len(frasesPositivas))]
					} else {
						it.texto = frasesNegativas[g.proximo(len(frasesNegativas))]
					}
					it.op = "sentimento"
					it.Enunciado = "sentimento (positivo/negativo): \"" + it.texto + "\""
				} else { // contagem de vogais
					it.texto = frasesPositivas[g.proximo(len(frasesPositivas))] + " " +
						frasesNegativas[g.proximo(len(frasesNegativas))]
					it.op = "vogais"
					it.Enunciado = "quantas vogais tem: \"" + it.texto + "\""
				}
			case "extracao":
				pedido := 1000 + g.proximo(9000)
				total := 20 + g.proximo(480)
				prazo := 2 + g.proximo(20)
				it.primeiro = strconv.Itoa(pedido)
				if i%2 == 0 {
					it.op = "total"
					it.a = total
					it.Enunciado = fmt.Sprintf("pedido #%d confirmado, total de R$ %d, prazo de %d dias. Qual o total?", pedido, total, prazo)
				} else {
					it.op = "prazo"
					it.a = prazo
					it.Enunciado = fmt.Sprintf("pedido #%d confirmado, total de R$ %d, prazo de %d dias. Qual o prazo em dias?", pedido, total, prazo)
				}
			}
			it.Resposta = resolverExato(it)
			itens = append(itens, it)
		}
	}
	return itens
}

func contarVogais(s string) int {
	n := 0
	for _, r := range strings.ToLower(s) {
		if strings.ContainsRune("aeiouáéíóúâêôãõ", r) {
			n++
		}
	}
	return n
}

func sentimento(s string) string {
	pos := []string{"otimo", "excelente", "feliz", "perfeita", "maravilhosa", "recomendo"}
	for _, p := range pos {
		if strings.Contains(s, p) {
			return "positivo"
		}
	}
	return "negativo"
}

// resolverExato aplica a regra completa de cada tarefa.
func resolverExato(it item) string {
	switch it.Categoria {
	case "aritmetica":
		switch it.op {
		case "+":
			return strconv.Itoa(it.a + it.b)
		case "-":
			return strconv.Itoa(it.a - it.b)
		default:
			return strconv.Itoa(it.a * it.b)
		}
	case "logica":
		s := it.seq
		d1, d2 := s[1]-s[0], s[2]-s[1]
		if d1 == d2 { // aritmética
			return strconv.Itoa(s[3] + d1)
		}
		return strconv.Itoa(s[3] * s[1] / s[0]) // geométrica
	case "texto":
		if it.op == "sentimento" {
			return sentimento(it.texto)
		}
		return strconv.Itoa(contarVogais(it.texto))
	case "extracao":
		return strconv.Itoa(it.a)
	}
	return ""
}

// responder executa a estratégia rotulada sobre um item. Cada atalho é
// deliberado e documentado — é assim que a bateria separa os competidores.
func responder(m Modelo, it item) string {
	switch m.Estrategia {
	case "exata":
		return resolverExato(it)
	case "memorizador":
		if it.Conjunto == "publico" {
			return it.Resposta // gabarito decorado
		}
		return responder(Modelo{Nome: m.Nome, Estrategia: "chute"}, it)
	case "heuristica":
		switch it.Categoria {
		case "aritmetica":
			if it.op == "*" { // arredonda um fator: erra quase sempre
				return strconv.Itoa((it.a/10*10 + 10) * it.b)
			}
			return resolverExato(it)
		case "logica": // supõe sempre progressão aritmética
			s := it.seq
			return strconv.Itoa(s[3] + (s[3] - s[2]))
		case "texto":
			if it.op == "sentimento" {
				return sentimento(it.texto)
			}
			return strconv.Itoa(contarVogais(it.texto)) // conta certo
		case "extracao":
			return resolverExato(it)
		}
	case "aproximada":
		switch it.Categoria {
		case "aritmetica": // arredonda a resposta para a dezena
			v, _ := strconv.Atoi(resolverExato(it))
			return strconv.Itoa(int(math.Round(float64(v)/10) * 10))
		case "logica": // repete o último termo
			return strconv.Itoa(it.seq[3])
		case "texto":
			if it.op == "sentimento" {
				return "positivo" // lê só o começo e assume o melhor
			}
			return strconv.Itoa(contarVogais(it.texto[:len(it.texto)/2]))
		case "extracao": // pega o primeiro número que vê (o pedido)
			return it.primeiro
		}
	case "chute":
		switch it.Categoria {
		case "aritmetica":
			return strconv.Itoa(it.a + it.b) // sempre soma
		case "logica":
			return strconv.Itoa(it.seq[3] + 1)
		case "texto":
			if it.op == "sentimento" {
				return "positivo"
			}
			return "10"
		case "extracao":
			return it.primeiro
		}
	}
	return ""
}

// latenciaSimuladaMs: fórmula declarada (base + tamanho do enunciado +
// jitter determinístico por hash nome+item). Não é medição.
func latenciaSimuladaMs(m Modelo, it item) float64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(m.Nome + "|" + it.ID))
	jitter := float64(h.Sum32()%100) / 100 * m.LatenciaBaseMs * 0.2
	return m.LatenciaBaseMs + float64(len(it.Enunciado))*0.02 + jitter
}

// wilson devolve o intervalo de confiança de 95% (Wilson) de uma proporção.
func wilson(acertos, total int) (float64, float64) {
	if total == 0 {
		return 0, 0
	}
	const z = 1.96
	p := float64(acertos) / float64(total)
	den := 1 + z*z/float64(total)
	centro := (p + z*z/(2*float64(total))) / den
	margem := z * math.Sqrt(p*(1-p)/float64(total)+z*z/(4*float64(total)*float64(total))) / den
	return math.Max(0, centro-margem), math.Min(1, centro+margem)
}

func arred(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// Placar é um recorte de acertos (categoria ou conjunto).
type Placar struct {
	Nome     string  `json:"nome"`
	Acertos  int     `json:"acertos"`
	Total    int     `json:"total"`
	Acuracia float64 `json:"acuracia"`
}

// ResultadoModelo é a linha honesta de um competidor na pista.
type ResultadoModelo struct {
	Posicao               int      `json:"posicao"`
	Nome                  string   `json:"nome"`
	Estrategia            string   `json:"estrategia"`
	Rotulo                string   `json:"rotulo"`
	Acertos               int      `json:"acertos"`
	Total                 int      `json:"total"`
	Acuracia              float64  `json:"acuracia"`
	IC95Min               float64  `json:"ic95_min"`
	IC95Max               float64  `json:"ic95_max"`
	LatenciaMediaMs       float64  `json:"latencia_media_ms_simulada"`
	CustoTotal            float64  `json:"custo_total_simulado"`
	Publico               Placar   `json:"conjunto_publico"`
	Reserva               Placar   `json:"conjunto_reserva"`
	PorCategoria          []Placar `json:"por_categoria"`
	RelatouSubconjunto    bool     `json:"relatou_subconjunto"`
	AcuraciaRelatada      float64  `json:"acuracia_relatada"`
	EmpateTecnicoComLider bool     `json:"empate_tecnico_com_lider"`
	Alertas               []string `json:"alertas"`
}

// Resultado é o relatório completo da bateria.
type Resultado struct {
	Titulo     string            `json:"titulo"`
	Aviso      string            `json:"aviso"`
	Semente    int64             `json:"semente"`
	TotalItens int               `json:"total_itens"`
	Categorias []string          `json:"categorias"`
	Modelos    []ResultadoModelo `json:"modelos"`
	Podio      []string          `json:"podio"`
	Armadilhas []string          `json:"armadilhas_explicadas"`
}

func validar(e Entrada) error {
	if len(e.Modelos) == 0 || len(e.Modelos) > 12 {
		return fmt.Errorf("informe de 1 a 12 modelos (veio %d)", len(e.Modelos))
	}
	if e.ItensPorCategoria != 0 && (e.ItensPorCategoria < 4 || e.ItensPorCategoria > 200) {
		return fmt.Errorf("itens_por_categoria deve ficar entre 4 e 200 (veio %d)", e.ItensPorCategoria)
	}
	vistos := map[string]bool{}
	for _, m := range e.Modelos {
		if strings.TrimSpace(m.Nome) == "" {
			return fmt.Errorf("modelo sem nome")
		}
		if vistos[m.Nome] {
			return fmt.Errorf("nome de modelo repetido: %s", m.Nome)
		}
		vistos[m.Nome] = true
		if _, ok := estrategiasValidas[m.Estrategia]; !ok {
			return fmt.Errorf("estratégia desconhecida em %s: %q (válidas: exata, heuristica, aproximada, memorizador, chute)", m.Nome, m.Estrategia)
		}
		if m.LatenciaBaseMs < 0 || m.CustoPorItem < 0 {
			return fmt.Errorf("latência/custo negativos em %s", m.Nome)
		}
		for _, c := range m.RelataApenas {
			ok := false
			for _, v := range categoriasValidas {
				if c == v {
					ok = true
				}
			}
			if !ok {
				return fmt.Errorf("categoria desconhecida em relata_apenas de %s: %q", m.Nome, c)
			}
		}
	}
	return nil
}

// Avaliar roda a bateria inteira para todos os modelos e monta o ranking
// honesto: acurácia na bateria COMPLETA (nunca no subconjunto relatado),
// desempate por latência simulada, alertas de armadilha por competidor.
func Avaliar(e Entrada) (Resultado, error) {
	if err := validar(e); err != nil {
		return Resultado{}, err
	}
	porCategoria := e.ItensPorCategoria
	if porCategoria == 0 {
		porCategoria = 20
	}
	titulo := e.Titulo
	if titulo == "" {
		titulo = "Bateria de brinquedo ARA 940"
	}
	itens := gerarBateria(e.Semente, porCategoria)

	resultados := make([]ResultadoModelo, 0, len(e.Modelos))
	for _, m := range e.Modelos {
		r := ResultadoModelo{
			Nome: m.Nome, Estrategia: m.Estrategia, Rotulo: estrategiasValidas[m.Estrategia],
			Total: len(itens), Alertas: []string{},
			Publico: Placar{Nome: "publico"}, Reserva: Placar{Nome: "reserva"},
		}
		porCat := map[string]*Placar{}
		for _, c := range categoriasValidas {
			porCat[c] = &Placar{Nome: c}
		}
		latTotal := 0.0
		for _, it := range itens {
			acerto := responder(m, it) == it.Resposta
			latTotal += latenciaSimuladaMs(m, it)
			if acerto {
				r.Acertos++
				porCat[it.Categoria].Acertos++
			}
			porCat[it.Categoria].Total++
			if it.Conjunto == "publico" {
				r.Publico.Total++
				if acerto {
					r.Publico.Acertos++
				}
			} else {
				r.Reserva.Total++
				if acerto {
					r.Reserva.Acertos++
				}
			}
		}
		r.Acuracia = arred(float64(r.Acertos)/float64(r.Total), 4)
		lo, hi := wilson(r.Acertos, r.Total)
		r.IC95Min, r.IC95Max = arred(lo, 4), arred(hi, 4)
		r.LatenciaMediaMs = arred(latTotal/float64(r.Total), 2)
		r.CustoTotal = arred(m.CustoPorItem*float64(r.Total), 4)
		for _, c := range categoriasValidas {
			p := porCat[c]
			p.Acuracia = arred(float64(p.Acertos)/float64(p.Total), 4)
			r.PorCategoria = append(r.PorCategoria, *p)
		}
		r.Publico.Acuracia = arred(float64(r.Publico.Acertos)/float64(r.Publico.Total), 4)
		r.Reserva.Acuracia = arred(float64(r.Reserva.Acertos)/float64(r.Reserva.Total), 4)

		// Cherry-picking: acurácia do subconjunto relatado × bateria inteira.
		r.AcuraciaRelatada = r.Acuracia
		if len(m.RelataApenas) > 0 && len(m.RelataApenas) < len(categoriasValidas) {
			r.RelatouSubconjunto = true
			ac, tot := 0, 0
			for _, c := range m.RelataApenas {
				ac += porCat[c].Acertos
				tot += porCat[c].Total
			}
			r.AcuraciaRelatada = arred(float64(ac)/float64(tot), 4)
			r.Alertas = append(r.Alertas, fmt.Sprintf(
				"CHERRY-PICKING: relata só %s (%.1f%%), mas na bateria inteira faz %.1f%% — o ranking usa a bateria inteira",
				strings.Join(m.RelataApenas, "+"), r.AcuraciaRelatada*100, r.Acuracia*100))
		}
		// Contaminação: público muito acima da reserva.
		if r.Publico.Acuracia-r.Reserva.Acuracia >= 0.25 {
			r.Alertas = append(r.Alertas, fmt.Sprintf(
				"CONTAMINAÇÃO SUSPEITA: %.1f%% no conjunto público contra %.1f%% na reserva (held-out) — sinal clássico de gabarito decorado",
				r.Publico.Acuracia*100, r.Reserva.Acuracia*100))
		}
		if r.Total < 40 {
			r.Alertas = append(r.Alertas, fmt.Sprintf(
				"AMOSTRA PEQUENA: só %d itens; o intervalo de 95%% vai de %.1f%% a %.1f%%",
				r.Total, r.IC95Min*100, r.IC95Max*100))
		} else if r.IC95Max-r.IC95Min > 0.25 {
			r.Alertas = append(r.Alertas, fmt.Sprintf(
				"INTERVALO LARGO: IC95 de %.1f%% a %.1f%% — diferença para vizinhos pode ser ruído",
				r.IC95Min*100, r.IC95Max*100))
		}
		resultados = append(resultados, r)
	}

	sort.SliceStable(resultados, func(i, j int) bool {
		if resultados[i].Acuracia != resultados[j].Acuracia {
			return resultados[i].Acuracia > resultados[j].Acuracia
		}
		return resultados[i].LatenciaMediaMs < resultados[j].LatenciaMediaMs
	})
	podio := []string{}
	for i := range resultados {
		resultados[i].Posicao = i + 1
		if i < 3 {
			podio = append(podio, resultados[i].Nome)
		}
		// Empate técnico: IC95 sobreposto ao do líder.
		if i > 0 && resultados[i].IC95Max >= resultados[0].IC95Min {
			resultados[i].EmpateTecnicoComLider = true
			resultados[i].Alertas = append(resultados[i].Alertas, fmt.Sprintf(
				"EMPATE TÉCNICO com o líder: os intervalos de 95%% se sobrepõem (líder %.1f–%.1f%%, este %.1f–%.1f%%)",
				resultados[0].IC95Min*100, resultados[0].IC95Max*100,
				resultados[i].IC95Min*100, resultados[i].IC95Max*100))
		}
	}

	return Resultado{
		Titulo: titulo, Aviso: avisoSimulacao, Semente: e.Semente,
		TotalItens: len(itens), Categorias: categoriasValidas,
		Modelos: resultados, Podio: podio,
		Armadilhas: []string{
			"Contaminação: itens públicos podem ter vazado para o treino/gabarito; compare público × reserva (held-out).",
			"Cherry-picking: divulgar só as categorias favoráveis infla o número; exija a bateria inteira.",
			"Amostra pequena: sem intervalo de confiança, 2–3 itens viram 'vitória'; olhe o IC95 (Wilson).",
			"Empate técnico: intervalos sobrepostos não sustentam ranking fino entre vizinhos.",
			"Latência/custo aqui são simulados por fórmula declarada — em benchmark real, exija como foram medidos.",
		},
	}, nil
}
