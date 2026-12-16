package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// DesenhoSVG: a obra em escala, vista de cima — areia, mar na borda e o
// traço de pedras sobre a paisagem, com barra de escala.
func DesenhoSVG(e Entrada) (string, error) {
	pts, err := PontosTraco(e.Forma, e.RaioM, e.Voltas)
	if err != nil {
		return "", err
	}
	const W, H = 960, 640
	cx, cy := W/2.0, H/2.0+30
	escala := 250.0 / e.RaioM // px por metro
	var pedras strings.Builder
	// uma pedra a cada espacamento ao longo do traço
	acumulado, proxima := 0.0, 0.0
	for i, p := range pts {
		if i > 0 {
			acumulado += math.Hypot(p[0]-pts[i-1][0], p[1]-pts[i-1][1])
		}
		if acumulado >= proxima {
			proxima += e.EspacamentoM
			x, y := cx+p[0]*escala, cy+p[1]*escala
			r := 4.5 + float64((i*7)%3)
			fmt.Fprintf(&pedras,
				`<circle cx="%.0f" cy="%.0f" r="%.1f" fill="#7a7264" stroke="#4c463c" stroke-width="1.5"/>`,
				x, y, r)
		}
	}
	// pegadas de ida e volta na areia
	var pegadas strings.Builder
	for i := 0; i < 9; i++ {
		x := 90.0 + float64(i)*46
		y := H - 70.0 - float64(i)*16
		fmt.Fprintf(&pegadas,
			`<ellipse cx="%.0f" cy="%.0f" rx="7" ry="12" fill="#00000018" transform="rotate(-24 %.0f %.0f)"/>`,
			x, y, x, y)
	}
	barraM := 5.0
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
		`<rect width="%d" height="%d" fill="#e8d9b0"/>`+
		`<path d="M0 0 H%d V86 Q %d 128 %d 92 T 0 108 Z" fill="#2e7f86"/>`+
		`<path d="M0 104 Q %d 138 %d 100 T %d 116" fill="none" stroke="#f4f1e8" stroke-width="7" opacity="0.9"/>`+
		`%s%s`+
		`<text x="40" y="44" font-family="Arial" font-size="26" font-weight="bold" fill="#f4f1e8">ARA 894 · %s</text>`+
		`<g font-family="monospace" font-size="15" fill="#4c463c">`+
		`<rect x="40" y="%d" width="%.0f" height="7" fill="#4c463c"/>`+
		`<text x="40" y="%d">0</text><text x="%.0f" y="%d">%.0f m</text>`+
		`<text x="%d" y="%d" text-anchor="end">%s · raio %.0f m · vista aérea</text></g></svg>`,
		W, H, W, H, W, H,
		W, W/2, W/4, W/4, W/2, W,
		pegadas.String(), pedras.String(),
		html.EscapeString(e.Titulo),
		H-46, barraM*escala, H-18, 40+barraM*escala-16, H-18, barraM,
		W-40, H-18, e.Forma, e.RaioM), nil
}

// GraficoSVG determinístico: massa movida por material na geometria da demo.
func GraficoSVG() string {
	demo := Demo()
	pts, _ := PontosTraco(demo.Forma, demo.RaioM, demo.Voltas)
	unidades := math.Ceil(Comprimento(pts) / demo.EspacamentoM)
	type barra struct {
		nome  string
		valor float64
		cor   string
	}
	cores := []string{"#7a7264", "#e0a458", "#d9c27a", "#8a6844", "#7fb069", "#b03a2e"}
	var barras []barra
	maxv := 1.0
	for i, m := range Materiais {
		v := unidades * m.MassaKgUnid
		if v > maxv {
			maxv = v
		}
		barras = append(barras, barra{m.Nome, v, cores[i%len(cores)]})
	}
	const W, H, base = 920, 480, 390.0
	passo := 800.0 / float64(len(barras))
	var corpo strings.Builder
	for i, b := range barras {
		alt := math.Max(3, 290*b.valor/maxv)
		x := 60 + float64(i)*passo
		fmt.Fprintf(&corpo,
			`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="4" fill="%s" stroke="#4c463c" stroke-width="2"/>`+
				`<text x="%.0f" y="%.0f" font-family="monospace" font-size="18" text-anchor="middle" fill="#33302a">%.0f kg</text>`+
				`<text x="%.0f" y="%.0f" font-family="monospace" font-size="12.5" text-anchor="middle" fill="#33302a">%s</text>`,
			x, base-alt, passo-20, alt, b.cor,
			x+(passo-20)/2, base-alt-10, b.valor,
			x+(passo-20)/2, base+24, html.EscapeString(b.nome))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
		`<rect width="%d" height="%d" fill="#f3ecd9"/>`+
		`<text x="40" y="50" font-family="Arial" font-size="26" font-weight="bold" fill="#33302a">ARA 894 · massa movida por material (espiral da demo)</text>`+
		`<line x1="50" y1="%.0f" x2="880" y2="%.0f" stroke="#33302a" stroke-width="3"/>%s`+
		`<text x="40" y="462" font-family="monospace" font-size="15" fill="#6b6455">material do local e devolvido = massa que volta para a paisagem · gerado pelo próprio código</text></svg>`+"\n",
		W, H, W, H, W, H, base, base, corpo.String())
}
