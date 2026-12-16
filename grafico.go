package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a pista da demo: uma raia de atletismo por competidor,
// corredor posicionado pela acurácia, bigode do IC95 e pódio. Determinístico.
func GraficoSVG() string {
	r, err := Avaliar(EntradaDemo())
	if err != nil {
		panic(err)
	}
	cores := []string{"#f4c542", "#c0c8ce", "#cd7f32", "#3e7cb1", "#7d5ba6", "#4e9a51"}
	const largura, margemEsq, margemDir, topo, alturaRaia = 860, 210, 90, 78, 46
	altura := topo + len(r.Modelos)*alturaRaia + 96
	xDe := func(frac float64) float64 {
		return float64(margemEsq) + frac*float64(largura-margemEsq-margemDir)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#2e5d3a"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="34" font-family="Georgia,serif" font-size="22" fill="#fdf6e3">ARA 940 · Pista dos Benchmarks Honestos</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="56" font-family="monospace" font-size="12" fill="#cfe3cf">%d itens · estratégias rotuladas, não são LLMs · bigode = IC95 (Wilson)</text>`+"\n", r.TotalItens)
	// pista de terra batida
	fmt.Fprintf(&b, `<rect x="12" y="%d" width="%d" height="%d" fill="#b5523c"/>`+"\n",
		topo-8, largura-24, len(r.Modelos)*alturaRaia+16)
	// linha de chegada xadrez
	chegadaX := xDe(1.0)
	for i := 0; i < len(r.Modelos)*alturaRaia/12+2; i++ {
		cor := "#fdf6e3"
		if i%2 == 1 {
			cor = "#222222"
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="10" height="12" fill="%s"/>`+"\n", chegadaX, topo-8+i*12, cor)
	}
	for _, pct := range []float64{0, 0.25, 0.5, 0.75, 1} {
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="10" fill="#fdf6e3" text-anchor="middle">%.0f%%</text>`+"\n",
			xDe(pct), topo+len(r.Modelos)*alturaRaia+26, pct*100)
	}
	for i, m := range r.Modelos {
		y := topo + i*alturaRaia
		// linha branca da raia
		fmt.Fprintf(&b, `<line x1="12" y1="%d" x2="%d" y2="%d" stroke="#fdf6e3" stroke-width="2" stroke-dasharray="14 8"/>`+"\n",
			y+alturaRaia-4, largura-12, y+alturaRaia-4)
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="15" fill="#fdf6e3">%d</text>`+"\n", y+26, m.Posicao)
		fmt.Fprintf(&b, `<text x="48" y="%d" font-family="Georgia,serif" font-size="13" fill="#fdf6e3">%s</text>`+"\n", y+18, m.Nome)
		fmt.Fprintf(&b, `<text x="48" y="%d" font-family="monospace" font-size="10" fill="#f3d9c8">%s</text>`+"\n", y+34, m.Estrategia)
		// bigode do IC95
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#fdf6e3" stroke-width="3"/>`+"\n",
			xDe(m.IC95Min), y+20, xDe(m.IC95Max), y+20)
		// corredor
		cx := xDe(m.Acuracia)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%d" r="11" fill="%s" stroke="#fdf6e3" stroke-width="2"/>`+"\n", cx, y+20, cores[i%len(cores)])
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#222222" text-anchor="middle">%d</text>`+"\n", cx, y+24, m.Posicao)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#fdf6e3">%.1f%%</text>`+"\n",
			cx+16, y+24, m.Acuracia*100)
	}
	// pódio
	baseY := altura - 18
	alturas := []int{34, 24, 16}
	ordem := []int{1, 0, 2} // prata, ouro, bronze
	rotulos := []string{"2", "1", "3"}
	for k, idx := range ordem {
		if idx >= len(r.Modelos) {
			continue
		}
		x := largura/2 - 150 + k*104
		h := alturas[k]
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="96" height="%d" fill="#e8ddc8" stroke="#8a7a5a"/>`+"\n", x, baseY-h, h)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="16" fill="#5a4a2a" text-anchor="middle">%s</text>`+"\n", x+48, baseY-h+20, rotulos[k])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="10" fill="#fdf6e3" text-anchor="middle">%s</text>`+"\n", x+48, baseY-h-6, r.Modelos[idx].Nome)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
