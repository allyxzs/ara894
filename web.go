package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

type respostaPlano struct {
	Plano
	Texto      string `json:"texto"`
	DesenhoSVG string `json:"desenho_svg"`
}

func montarResposta(e Entrada) (respostaPlano, error) {
	p, err := Planejar(e)
	if err != nil {
		return respostaPlano{}, err
	}
	desenho, err := DesenhoSVG(e)
	if err != nil {
		return respostaPlano{}, err
	}
	return respostaPlano{Plano: p, Texto: TextoPlano(e, p), DesenhoSVG: desenho}, nil
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{
			"ok": true, "agente": "ara894", "porta": Porta, "versao": Versao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resp, err := montarResposta(Demo())
		if err != nil {
			escreverJSON(w, 500, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, 200, resp)
	})
	mux.HandleFunc("/api/plano", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, 405, map[string]string{"erro": "use POST"})
			return
		}
		var e Entrada
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			escreverJSON(w, 400, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		resp, err := montarResposta(e)
		if err != nil {
			escreverJSON(w, 400, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, 200, resp)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, 404, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina())
	})
	return mux
}

func Serve() error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", Porta))
	if err != nil {
		return err
	}
	fmt.Printf("ARA 894 Land Art em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.Serve(ln, NovoMux())
}
