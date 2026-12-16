// CLI do ARA 894: demo, plano, desenho, grafico, serve, --version.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const Versao = "1.0.0"

const uso = `ARA 894 Land Art
uso:
  ara894 demo                      obra de demonstração (determinística, offline)
  ara894 plano exemplo/paisagem.json  plano a partir de um JSON
  ara894 desenho [saida.svg]       desenho em escala (vista aérea) da demo
  ara894 grafico [saida.svg]       gráfico de massa movida por material
  ara894 serve                     página local em 127.0.0.1:8940
  ara894 --version`

func main() {
	argv := os.Args[1:]
	cmd := ""
	if len(argv) > 0 {
		cmd = argv[0]
	}
	resto := []string{}
	if len(argv) > 1 {
		resto = argv[1:]
	}
	var err error
	switch cmd {
	case "", "-h", "--help", "ajuda":
		fmt.Println(uso)
	case "--version":
		fmt.Println("ara894 " + Versao)
	case "demo":
		e := Demo()
		var p Plano
		if p, err = Planejar(e); err == nil {
			fmt.Println(TextoPlano(e, p))
		}
	case "plano":
		if len(resto) == 0 {
			err = fmt.Errorf("informe o arquivo JSON da paisagem")
			break
		}
		var dados []byte
		if dados, err = os.ReadFile(resto[0]); err == nil {
			var e Entrada
			if err = json.Unmarshal(dados, &e); err == nil {
				var p Plano
				if p, err = Planejar(e); err == nil {
					fmt.Println(TextoPlano(e, p))
				}
			}
		}
	case "desenho":
		var svg string
		if svg, err = DesenhoSVG(Demo()); err == nil {
			if len(resto) > 0 {
				err = os.WriteFile(resto[0], []byte(svg+"\n"), 0o644)
				if err == nil {
					fmt.Println("desenho gravado em " + resto[0])
				}
			} else {
				fmt.Println(svg)
			}
		}
	case "grafico":
		dest := "assets/grafico.svg"
		if len(resto) > 0 {
			dest = resto[0]
		}
		if err = os.WriteFile(dest, []byte(GraficoSVG()), 0o644); err == nil {
			fmt.Println("gráfico gravado em " + dest)
		}
	case "serve":
		err = Serve()
	default:
		err = fmt.Errorf("comando desconhecido: %s\n%s", cmd, uso)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
