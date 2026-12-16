package main

import "fmt"

// EntradaDemo é a bateria fictícia fixa da demonstração: 6 estratégias
// rotuladas, 20 itens por categoria (80 no total), semente 940.
func EntradaDemo() Entrada {
	return Entrada{
		Titulo:            "Grande Prêmio da Bateria Honesta (demo)",
		Semente:           940,
		ItensPorCategoria: 20,
		Modelos: []Modelo{
			{Nome: "Regra Exata", Estrategia: "exata", LatenciaBaseMs: 12, CustoPorItem: 0.004},
			{Nome: "Heurística Enxuta", Estrategia: "heuristica", LatenciaBaseMs: 5, CustoPorItem: 0.001},
			{Nome: "Aproximadora Veloz", Estrategia: "aproximada", LatenciaBaseMs: 2, CustoPorItem: 0.0005},
			{Nome: "Memorizador do Gabarito", Estrategia: "memorizador", LatenciaBaseMs: 3, CustoPorItem: 0.001},
			{Nome: "Vitrine Seletiva", Estrategia: "heuristica", LatenciaBaseMs: 6, CustoPorItem: 0.001,
				RelataApenas: []string{"texto", "extracao"}},
			{Nome: "Chute Frequente", Estrategia: "chute", LatenciaBaseMs: 1, CustoPorItem: 0.0002},
		},
	}
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 940 — Benchmarks de IA (pista de atletismo)")
	fmt.Println(r.Aviso)
	fmt.Printf("\n%s · semente %d · %d itens (%s) · metade pública, metade reserva\n\n",
		r.Titulo, r.Semente, r.TotalItens, juntar(r.Categorias, ", "))
	for _, m := range r.Modelos {
		fmt.Printf("%d. %-24s [%s] %d/%d  %.1f%%  IC95 [%.1f, %.1f]  %.2fms  custo %.4f  público %.1f%% reserva %.1f%%\n",
			m.Posicao, m.Nome, m.Estrategia, m.Acertos, m.Total, m.Acuracia*100,
			m.IC95Min*100, m.IC95Max*100, m.LatenciaMediaMs, m.CustoTotal,
			m.Publico.Acuracia*100, m.Reserva.Acuracia*100)
		for _, a := range m.Alertas {
			fmt.Printf("   ALERTA %s: %s\n", m.Nome, a)
		}
	}
	fmt.Printf("\npódio: %s\n", juntar(r.Podio, " · "))
	fmt.Println("\narmadilhas de benchmark sinalizadas nesta bateria:")
	for _, a := range r.Armadilhas {
		fmt.Println(" -", a)
	}
}

func juntar(partes []string, sep string) string {
	s := ""
	for i, p := range partes {
		if i > 0 {
			s += sep
		}
		s += p
	}
	return s
}

func rodarDemo() error {
	r, err := Avaliar(EntradaDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
