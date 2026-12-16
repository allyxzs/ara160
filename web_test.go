package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	servidor := httptest.NewServer(NovoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara160" || health["porta"] != float64(1600) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo["agente"] != "ara160" {
		t.Fatalf("demo inesperada: %v", demo)
	}
}

func TestPaginaEPostAvaliar(t *testing.T) {
	servidor := httptest.NewServer(NovoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	pagina := string(corpo[:n])
	if !strings.Contains(pagina, "Digitação Fluente") || !strings.Contains(pagina, "palavras por minuto") {
		t.Fatal("página sem os elementos esperados")
	}

	resp, err = http.Post(servidor.URL+"/api/avaliar", "application/json",
		strings.NewReader(`{"alvo":"casa","digitado":"casa","segundos":12}`))
	if err != nil {
		t.Fatal(err)
	}
	var resultado Resultado
	_ = json.NewDecoder(resp.Body).Decode(&resultado)
	resp.Body.Close()
	if resultado.Precisao != 100 || resultado.Corretos != 4 {
		t.Fatalf("avaliação inesperada: %+v", resultado)
	}
}
