package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	srv := httptest.NewServer(NovoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var d map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		t.Fatal(err)
	}
	if d["ok"] != true || d["agente"] != "ara894" || d["porta"] != float64(8940) {
		t.Fatalf("health inesperado: %v", d)
	}
}

func TestDemoEPagina(t *testing.T) {
	srv := httptest.NewServer(NovoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(corpo), "Espiral da maré baixa") {
		t.Fatalf("demo sem título: %s", corpo)
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(corpo), "LAND") || !strings.Contains(string(corpo), "toalha") {
		t.Fatal("página sem a praia/toalha")
	}
}

func TestPostPlanoComExemplo(t *testing.T) {
	srv := httptest.NewServer(NovoMux())
	defer srv.Close()
	dados, err := os.ReadFile("exemplo/paisagem.json")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(srv.URL+"/api/plano", "application/json",
		strings.NewReader(string(dados)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var p respostaPlano
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	if p.Unidades <= 0 || !strings.Contains(p.DesenhoSVG, "<svg") {
		t.Fatalf("plano incompleto: %+v", p)
	}
}

func TestPostInvalido(t *testing.T) {
	srv := httptest.NewServer(NovoMux())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/plano", "application/json",
		strings.NewReader(`{"forma":"espiral","material":"cimento","raio_m":10,"voltas":2,"espacamento_m":0.5}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("status %d, esperado 400", resp.StatusCode)
	}
}
