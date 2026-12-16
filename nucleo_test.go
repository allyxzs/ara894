package main

import (
	"math"
	"strings"
	"testing"
)

func TestEspiralComprimento(t *testing.T) {
	pts, err := PontosTraco("espiral", 18, 4)
	if err != nil {
		t.Fatal(err)
	}
	// último ponto sobre o raio máximo
	ult := pts[len(pts)-1]
	if r := math.Hypot(ult[0], ult[1]); math.Abs(r-18) > 0.01 {
		t.Fatalf("raio final %.2f, esperado 18", r)
	}
	c := Comprimento(pts)
	if c < 200 || c > 260 {
		t.Fatalf("comprimento da espiral fora do esperado: %.1f m", c)
	}
}

func TestCirculosComprimento(t *testing.T) {
	pts, err := PontosTraco("circulos", 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	esperado := 2*math.Pi*5 + 2*math.Pi*10
	if c := ComprimentoTraco("circulos", 10, 2, pts); math.Abs(c-esperado) > 0.01 {
		t.Fatalf("comprimento %.1f, esperado ~%.1f", c, esperado)
	}
}

func TestDemoPlano(t *testing.T) {
	p, err := Planejar(Demo())
	if err != nil {
		t.Fatal(err)
	}
	if p.Unidades <= 0 || p.MassaMovidaKg <= 0 {
		t.Fatalf("unidades/massa inválidas: %+v", p)
	}
	if p.NotaImpacto != 93 { // falta só registro (peso 1 de 14)
		t.Fatalf("nota %d, esperada 93", p.NotaImpacto)
	}
	if !strings.Contains(p.Veredito, "liberada") {
		t.Fatalf("veredito inesperado: %s", p.Veredito)
	}
	if p.MosaicoFotos != 1 || p.AltitudeFotoM > 120 {
		t.Fatalf("registro aéreo inesperado: %.0f m, mosaico %d", p.AltitudeFotoM, p.MosaicoFotos)
	}
}

func TestObraGrandePedeMosaico(t *testing.T) {
	e := Demo()
	e.RaioM = 200
	p, err := Planejar(e)
	if err != nil {
		t.Fatal(err)
	}
	if p.MosaicoFotos < 2 {
		t.Fatalf("raio 200 m deveria pedir mosaico, altitude %.0f", p.AltitudeFotoM)
	}
}

func TestSemAutorizacaoBloqueia(t *testing.T) {
	e := Demo()
	e.Permissoes["autorizacao_local"] = false
	p, _ := Planejar(e)
	if !strings.Contains(p.Veredito, "não monte ainda") || len(p.Criticos) == 0 {
		t.Fatalf("deveria bloquear: %+v", p)
	}
}

func TestMaterialDeForaZeraItens(t *testing.T) {
	e := Demo()
	e.Material = "pedra trazida de fora"
	p, _ := Planejar(e)
	if len(p.Criticos) == 0 {
		t.Fatal("material de fora deveria gerar crítico faltando")
	}
	achou := false
	for _, f := range p.Faltantes {
		if strings.Contains(f, "Devolução") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("devolução deveria faltar: %v", p.Faltantes)
	}
}

func TestValidacoes(t *testing.T) {
	e := Demo()
	e.Forma = "triangulo"
	if _, err := Planejar(e); err == nil {
		t.Fatal("forma inválida deveria falhar")
	}
	e = Demo()
	e.Material = "cimento"
	if _, err := Planejar(e); err == nil {
		t.Fatal("material inválido deveria falhar")
	}
	e = Demo()
	e.EspacamentoM = 0
	if _, err := Planejar(e); err == nil {
		t.Fatal("espaçamento zero deveria falhar")
	}
}

func TestDesenhoEGraficoDeterministicos(t *testing.T) {
	svg1, err := DesenhoSVG(Demo())
	if err != nil {
		t.Fatal(err)
	}
	svg2, _ := DesenhoSVG(Demo())
	if svg1 != svg2 || !strings.Contains(svg1, "vista aérea") {
		t.Fatal("desenho não determinístico ou sem legenda")
	}
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "massa movida") {
		t.Fatal("gráfico não determinístico")
	}
}

func TestTextoDemo(t *testing.T) {
	e := Demo()
	p, _ := Planejar(e)
	txt := TextoPlano(e, p)
	for _, trecho := range []string{"Espiral da maré baixa", "pedra da praia", "impacto/permissão"} {
		if !strings.Contains(txt, trecho) {
			t.Fatalf("texto sem %q:\n%s", trecho, txt)
		}
	}
}
