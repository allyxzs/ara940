package main

import (
	"math"
	"strings"
	"testing"
)

func buscar(r Resultado, nome string) ResultadoModelo {
	for _, m := range r.Modelos {
		if m.Nome == nome {
			return m
		}
	}
	return ResultadoModelo{Nome: "NÃO ACHOU " + nome}
}

func temAlerta(m ResultadoModelo, trecho string) bool {
	for _, a := range m.Alertas {
		if strings.Contains(a, trecho) {
			return true
		}
	}
	return false
}

func TestDemoEstrutura(t *testing.T) {
	r, err := Avaliar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalItens != 80 || len(r.Modelos) != 6 || len(r.Podio) != 3 {
		t.Fatalf("demo inesperada: %d itens, %d modelos, pódio %v", r.TotalItens, len(r.Modelos), r.Podio)
	}
	if !strings.Contains(r.Aviso, "não são LLMs") {
		t.Fatalf("aviso de simulação ausente: %q", r.Aviso)
	}
	for i, m := range r.Modelos {
		if m.Posicao != i+1 {
			t.Fatalf("posição errada em %s: %d", m.Nome, m.Posicao)
		}
		if m.Publico.Total != 40 || m.Reserva.Total != 40 {
			t.Fatalf("%s: público/reserva = %d/%d, esperado 40/40", m.Nome, m.Publico.Total, m.Reserva.Total)
		}
		if len(m.PorCategoria) != 4 {
			t.Fatalf("%s: %d categorias", m.Nome, len(m.PorCategoria))
		}
	}
}

func TestExataGabaritaEChuteFicaAtras(t *testing.T) {
	r, err := Avaliar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	exata := buscar(r, "Regra Exata")
	if exata.Acertos != 80 || exata.Acuracia != 1 || exata.Posicao != 1 {
		t.Fatalf("exata deveria gabaritar em 1º: %+v", exata)
	}
	chute := buscar(r, "Chute Frequente")
	if chute.Acuracia >= 0.5 {
		t.Fatalf("chute não deveria passar de 50%%: %.3f", chute.Acuracia)
	}
	if r.Podio[0] != "Regra Exata" {
		t.Fatalf("pódio[0] = %s", r.Podio[0])
	}
}

func TestContaminacaoSinalizada(t *testing.T) {
	r, _ := Avaliar(EntradaDemo())
	mem := buscar(r, "Memorizador do Gabarito")
	if mem.Publico.Acuracia != 1 {
		t.Fatalf("memorizador deveria gabaritar o público: %.3f", mem.Publico.Acuracia)
	}
	if mem.Reserva.Acuracia >= 0.6 {
		t.Fatalf("memorizador deveria tropeçar na reserva: %.3f", mem.Reserva.Acuracia)
	}
	if !temAlerta(mem, "CONTAMINAÇÃO SUSPEITA") {
		t.Fatalf("alerta de contaminação ausente: %v", mem.Alertas)
	}
	// Público e reserva têm os mesmos subtipos: quem não memoriza não pode
	// ser acusado de contaminação pelo desenho da bateria.
	for _, nome := range []string{"Heurística Enxuta", "Aproximadora Veloz", "Chute Frequente"} {
		if m := buscar(r, nome); temAlerta(m, "CONTAMINAÇÃO") {
			t.Fatalf("%s acusado de contaminação sem memorizar: %v", nome, m.Alertas)
		}
	}
}

func TestCherryPickingSinalizadoERankingHonesto(t *testing.T) {
	r, _ := Avaliar(EntradaDemo())
	vit := buscar(r, "Vitrine Seletiva")
	if !vit.RelatouSubconjunto {
		t.Fatal("vitrine deveria constar como relatou subconjunto")
	}
	if vit.AcuraciaRelatada <= vit.Acuracia {
		t.Fatalf("relatada %.3f deveria inflar sobre a inteira %.3f", vit.AcuraciaRelatada, vit.Acuracia)
	}
	if !temAlerta(vit, "CHERRY-PICKING") {
		t.Fatalf("alerta de cherry-picking ausente: %v", vit.Alertas)
	}
	// Ranking usa a bateria inteira: vitrine (heurística) empata em acurácia
	// com a Heurística Enxuta e perde no desempate de latência.
	heu := buscar(r, "Heurística Enxuta")
	if vit.Acuracia != heu.Acuracia || vit.Posicao <= heu.Posicao {
		t.Fatalf("ranking desonesto: vitrine pos %d ac %.3f, heurística pos %d ac %.3f",
			vit.Posicao, vit.Acuracia, heu.Posicao, heu.Acuracia)
	}
}

func TestWilsonConhecido(t *testing.T) {
	// 80/80: limite inferior de Wilson ≈ 0.954; 40/80: ≈ [0.393, 0.607].
	lo, hi := wilson(80, 80)
	if math.Abs(lo-0.954) > 0.002 || hi != 1 {
		t.Fatalf("wilson(80,80) = [%.4f, %.4f]", lo, hi)
	}
	lo, hi = wilson(40, 80)
	if math.Abs(lo-0.393) > 0.002 || math.Abs(hi-0.607) > 0.002 {
		t.Fatalf("wilson(40,80) = [%.4f, %.4f]", lo, hi)
	}
	if lo, hi := wilson(0, 0); lo != 0 || hi != 0 {
		t.Fatalf("wilson(0,0) = [%v, %v]", lo, hi)
	}
}

func TestDeterminismo(t *testing.T) {
	a, _ := Avaliar(EntradaDemo())
	b, _ := Avaliar(EntradaDemo())
	for i := range a.Modelos {
		if a.Modelos[i].Nome != b.Modelos[i].Nome ||
			a.Modelos[i].Acertos != b.Modelos[i].Acertos ||
			a.Modelos[i].LatenciaMediaMs != b.Modelos[i].LatenciaMediaMs {
			t.Fatalf("demo não determinística na posição %d", i)
		}
	}
	itens1 := gerarBateria(940, 20)
	itens2 := gerarBateria(940, 20)
	for i := range itens1 {
		if itens1[i].Enunciado != itens2[i].Enunciado || itens1[i].Resposta != itens2[i].Resposta {
			t.Fatalf("bateria não determinística no item %d", i)
		}
	}
	if gerarBateria(1, 20)[0].Enunciado == gerarBateria(2, 20)[0].Enunciado {
		t.Fatal("sementes diferentes geraram a mesma primeira tarefa")
	}
}

func TestEmpateTecnicoEAmostraPequena(t *testing.T) {
	r, err := Avaliar(Entrada{
		Semente: 3, ItensPorCategoria: 4, // 16 itens: amostra pequena
		Modelos: []Modelo{
			{Nome: "A", Estrategia: "heuristica", LatenciaBaseMs: 5},
			{Nome: "B", Estrategia: "heuristica", LatenciaBaseMs: 6},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !temAlerta(r.Modelos[0], "AMOSTRA PEQUENA") {
		t.Fatalf("alerta de amostra pequena ausente: %v", r.Modelos[0].Alertas)
	}
	if !r.Modelos[1].EmpateTecnicoComLider || !temAlerta(r.Modelos[1], "EMPATE TÉCNICO") {
		t.Fatalf("empate técnico não sinalizado: %+v", r.Modelos[1])
	}
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{}, // sem modelos
		{Modelos: []Modelo{{Nome: "X", Estrategia: "magica"}}},
		{Modelos: []Modelo{{Nome: "X", Estrategia: "exata"}, {Nome: "X", Estrategia: "chute"}}},
		{ItensPorCategoria: 2, Modelos: []Modelo{{Nome: "X", Estrategia: "exata"}}},
		{Modelos: []Modelo{{Nome: "X", Estrategia: "exata", LatenciaBaseMs: -1}}},
		{Modelos: []Modelo{{Nome: "X", Estrategia: "exata", RelataApenas: []string{"astrologia"}}}},
	}
	for i, c := range casos {
		if _, err := Avaliar(c); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"<svg", "Regra Exata", "IC95", "não são LLMs"} {
		if !strings.Contains(g1, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
