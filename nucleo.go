// ARA 894 Land Art — arte com e para a paisagem, planejada localmente.
//
// Desenha a obra em escala (espiral ou círculos concêntricos), conta o
// material natural, planeja o registro aéreo e pontua o impacto mínimo.
// Só biblioteca padrão, sem rede externa.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const Porta = 8940
const DataReferencia = "2026-12-16"

type Material struct {
	Nome        string
	MassaKgUnid float64 // massa média de uma unidade (pedra, concha...)
	DoLocal     bool    // coletado no próprio lugar da obra
	Devolve     bool    // volta ao lugar depois do registro
	Nota        string
}

var Materiais = []Material{
	{"pedra da praia", 1.8, true, true, "coleta e devolução na mesma maré"},
	{"conchas", 0.05, true, true, "só conchas vazias, sem moradores"},
	{"areia riscada", 0, true, true, "o desenho some na maré seguinte"},
	{"galhos caídos", 0.9, true, true, "nada de cortar galho vivo"},
	{"folhas secas", 0.01, true, true, "vento leva em horas — registre rápido"},
	{"pedra trazida de fora", 2.5, false, false, "evite: importa massa e pode importar espécie"},
}

func BuscaMaterial(nome string) (Material, error) {
	chave := strings.ToLower(strings.TrimSpace(nome))
	for _, m := range Materiais {
		if m.Nome == chave {
			return m, nil
		}
	}
	nomes := make([]string, len(Materiais))
	for i, m := range Materiais {
		nomes[i] = m.Nome
	}
	return Material{}, fmt.Errorf("material fora do catálogo: %q (opções: %s)",
		nome, strings.Join(nomes, ", "))
}

type ItemImpacto struct {
	Chave, Rotulo string
	Peso          int
}

var ChecklistImpacto = []ItemImpacto{
	{"autorizacao_local", "Autorização de quem cuida do local (parque, praia, fazenda)", 3},
	{"material_do_local", "Material coletado no próprio local, sem importar nada", 3},
	{"fora_de_area_sensivel", "Fora de área de ninho, restinga, duna móvel ou nascente", 3},
	{"devolucao_prevista", "Devolução do material ao lugar após o registro", 2},
	{"sem_pisotear", "Percurso de montagem sem pisotear vegetação nem tocar em fauna", 2},
	{"registro_sem_perturbacao", "Registro aéreo sem sobrevoar pessoas nem assustar aves", 1},
}

type Entrada struct {
	Titulo       string          `json:"titulo"`
	Forma        string          `json:"forma"` // "espiral" ou "circulos"
	RaioM        float64         `json:"raio_m"`
	Voltas       float64         `json:"voltas"`
	Material     string          `json:"material"`
	EspacamentoM float64         `json:"espacamento_m"` // distância entre unidades ao longo do traço
	Local        string          `json:"local"`
	Permissoes   map[string]bool `json:"permissoes"`
}

type Plano struct {
	Titulo         string   `json:"titulo"`
	Forma          string   `json:"forma"`
	Material       Material `json:"material"`
	RaioM          float64  `json:"raio_m"`
	AreaM2         float64  `json:"area_m2"`
	ComprimentoM   float64  `json:"comprimento_traco_m"`
	Unidades       int      `json:"unidades"`
	MassaMovidaKg  float64  `json:"massa_movida_kg"`
	TempoMontagemH float64  `json:"tempo_montagem_h"`
	AltitudeFotoM  float64  `json:"altitude_foto_m"`
	MosaicoFotos   int      `json:"mosaico_fotos"` // 1 = foto única; n = grade n×n
	NotaImpacto    int      `json:"nota_impacto"`
	Faltantes      []string `json:"faltantes"`
	Criticos       []string `json:"criticos_faltando"`
	Veredito       string   `json:"veredito"`
}

// Pontos do traço em coordenadas locais (metros, origem no centro).
func PontosTraco(forma string, raio, voltas float64) ([][2]float64, error) {
	if raio <= 0 || raio > 500 {
		return nil, fmt.Errorf("raio_m entre 0 e 500")
	}
	if voltas < 1 || voltas > 20 {
		return nil, fmt.Errorf("voltas entre 1 e 20")
	}
	var pts [][2]float64
	switch forma {
	case "espiral":
		// Espiral de Arquimedes: r cresce linear com o ângulo.
		thetaMax := 2 * math.Pi * voltas
		a := raio / thetaMax
		passos := int(voltas * 240)
		for i := 0; i <= passos; i++ {
			th := thetaMax * float64(i) / float64(passos)
			r := a * th
			pts = append(pts, [2]float64{r * math.Cos(th), r * math.Sin(th)})
		}
	case "circulos":
		aneis := int(math.Round(voltas))
		for anel := 1; anel <= aneis; anel++ {
			r := raio * float64(anel) / float64(aneis)
			passos := 180
			for i := 0; i <= passos; i++ {
				th := 2 * math.Pi * float64(i) / float64(passos)
				pts = append(pts, [2]float64{r * math.Cos(th), r * math.Sin(th)})
			}
		}
	default:
		return nil, fmt.Errorf("forma precisa ser \"espiral\" ou \"circulos\"")
	}
	return pts, nil
}

// ComprimentoTraco: nos círculos soma os anéis (sem contar o salto entre
// um anel e outro); na espiral integra os pontos do traço.
func ComprimentoTraco(forma string, raio, voltas float64, pts [][2]float64) float64 {
	if forma == "circulos" {
		aneis := int(math.Round(voltas))
		total := 0.0
		for anel := 1; anel <= aneis; anel++ {
			total += 2 * math.Pi * raio * float64(anel) / float64(aneis)
		}
		return total
	}
	return Comprimento(pts)
}

func Comprimento(pts [][2]float64) float64 {
	total := 0.0
	for i := 1; i < len(pts); i++ {
		total += math.Hypot(pts[i][0]-pts[i-1][0], pts[i][1]-pts[i-1][1])
	}
	return total
}

func Planejar(e Entrada) (Plano, error) {
	mat, err := BuscaMaterial(e.Material)
	if err != nil {
		return Plano{}, err
	}
	if e.EspacamentoM <= 0 || e.EspacamentoM > 5 {
		return Plano{}, fmt.Errorf("espacamento_m entre 0 e 5")
	}
	pts, err := PontosTraco(e.Forma, e.RaioM, e.Voltas)
	if err != nil {
		return Plano{}, err
	}
	comprimento := ComprimentoTraco(e.Forma, e.RaioM, e.Voltas, pts)
	unidades := int(math.Ceil(comprimento / e.EspacamentoM))
	massa := float64(unidades) * mat.MassaKgUnid
	// Montagem: ~25 s por unidade colocada + coleta proporcional à massa.
	tempoH := (float64(unidades)*25 + massa*6) / 3600
	// Registro aéreo: enquadrar o diâmetro com lente de 60° de abertura.
	altitude := e.RaioM / math.Tan(math.Pi/6)
	mosaico := 1
	if altitude > 120 { // teto usual de drone recreativo
		mosaico = int(math.Ceil(altitude / 120))
	}
	total, pontos := 0, 0
	var faltantes, criticos []string
	for _, item := range ChecklistImpacto {
		total += item.Peso
		ok := e.Permissoes[item.Chave]
		// material de fora zera o item mesmo se marcado
		if item.Chave == "material_do_local" && !mat.DoLocal {
			ok = false
		}
		if item.Chave == "devolucao_prevista" && !mat.Devolve {
			ok = false
		}
		if ok {
			pontos += item.Peso
		} else {
			faltantes = append(faltantes, item.Rotulo)
			if item.Peso >= 3 {
				criticos = append(criticos, item.Rotulo)
			}
		}
	}
	if faltantes == nil {
		faltantes = []string{}
	}
	if criticos == nil {
		criticos = []string{}
	}
	nota := int(math.Round(100 * float64(pontos) / float64(total)))
	veredito := ""
	switch {
	case len(criticos) > 0:
		veredito = "não monte ainda: falta item crítico de impacto/permissão"
	case nota >= 80:
		veredito = "obra liberada: impacto mínimo, registro e devolução previstos"
	case nota >= 50:
		veredito = "quase lá: feche os itens restantes antes da data"
	default:
		veredito = "cedo demais: resolva autorização e impacto antes de coletar material"
	}
	titulo := strings.TrimSpace(e.Titulo)
	if titulo == "" {
		titulo = "Obra sem título"
	}
	return Plano{
		Titulo: titulo, Forma: e.Forma, Material: mat, RaioM: e.RaioM,
		AreaM2: math.Pi * e.RaioM * e.RaioM, ComprimentoM: comprimento,
		Unidades: unidades, MassaMovidaKg: massa, TempoMontagemH: tempoH,
		AltitudeFotoM: altitude, MosaicoFotos: mosaico,
		NotaImpacto: nota, Faltantes: faltantes, Criticos: criticos,
		Veredito: veredito,
	}, nil
}

func Demo() Entrada {
	perm := map[string]bool{}
	for _, item := range ChecklistImpacto {
		perm[item.Chave] = item.Chave != "registro_sem_perturbacao"
	}
	return Entrada{
		Titulo: "Espiral da maré baixa", Forma: "espiral", RaioM: 18, Voltas: 4,
		Material: "pedra da praia", EspacamentoM: 0.45,
		Local: "faixa de areia firme, fora da restinga", Permissoes: perm,
	}
}

func TextoPlano(e Entrada, p Plano) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 894 Land Art — “%s” (%s)\n", p.Titulo, DataReferencia)
	fmt.Fprintf(&b, "forma: %s de %.0f m de raio (%.0f m²) · local: %s\n",
		p.Forma, p.RaioM, p.AreaM2, e.Local)
	fmt.Fprintf(&b, "traço: %.0f m · %d unidades de %s a cada %.2f m\n",
		p.ComprimentoM, p.Unidades, p.Material.Nome, e.EspacamentoM)
	fmt.Fprintf(&b, "material: %s — %.0f kg movidos · montagem ~%.1f h\n",
		p.Material.Nota, p.MassaMovidaKg, p.TempoMontagemH)
	if p.MosaicoFotos > 1 {
		fmt.Fprintf(&b, "registro aéreo: mosaico %d×%d a até 120 m (foto única pediria %.0f m)\n",
			p.MosaicoFotos, p.MosaicoFotos, p.AltitudeFotoM)
	} else {
		fmt.Fprintf(&b, "registro aéreo: foto única a ~%.0f m de altitude\n", p.AltitudeFotoM)
	}
	fmt.Fprintf(&b, "impacto/permissão: %d/100 — %s\n", p.NotaImpacto, p.Veredito)
	for _, f := range p.Faltantes {
		fmt.Fprintf(&b, "  falta: %s\n", f)
	}
	return strings.TrimRight(b.String(), "\n")
}

// Nomes ordenados do catálogo (para a página).
func NomesMateriais() []string {
	nomes := make([]string, len(Materiais))
	for i, m := range Materiais {
		nomes[i] = m.Nome
	}
	sort.Strings(nomes)
	return nomes
}
