package main

import (
	"strings"
	"testing"
)

func TestAvaliarPerfeito(t *testing.T) {
	alvo := "a pratica diaria transforma teclas em palavras" // 46 caracteres
	r, err := Avaliar(alvo, alvo, 60)
	if err != nil {
		t.Fatal(err)
	}
	if r.Corretos != 46 || r.Erros != 0 || r.Precisao != 100 {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if r.PPM != 9.2 { // 46/5 palavras em 1 minuto
		t.Fatalf("PPM esperado 9.2, veio %v", r.PPM)
	}
}

func TestAvaliarComErros(t *testing.T) {
	r, err := Avaliar("casa", "caza", 30)
	if err != nil {
		t.Fatal(err)
	}
	if r.Corretos != 3 || r.Erros != 1 || r.Precisao != 75 {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if r.ErrosPorCaractere["s"] != 1 {
		t.Fatalf("erro deveria ser no 's': %+v", r.ErrosPorCaractere)
	}
	if piores := PioresTeclas(r, 3); len(piores) != 1 || piores[0] != "s" {
		t.Fatalf("piores teclas: %v", piores)
	}
}

func TestAvaliarSegundosInvalidos(t *testing.T) {
	if _, err := Avaliar("a", "a", 0); err == nil {
		t.Fatal("segundos=0 deveria dar erro")
	}
}

func TestNiveis(t *testing.T) {
	casos := map[float64]string{10: "iniciante", 25: "básico", 42: "intermediário", 60: "avançado", 95: "profissional"}
	for ppm, esperado := range casos {
		if NivelPorPPM(ppm) != esperado {
			t.Fatalf("%v ppm deveria ser %s", ppm, esperado)
		}
	}
}

func TestTextosEDemo(t *testing.T) {
	if len(Textos) < 6 {
		t.Fatalf("poucos textos: %d", len(Textos))
	}
	if TextoPorNivel("avançado").Nivel != "avançado" {
		t.Fatal("texto por nível falhou")
	}
	d1, d2 := Demo(), Demo()
	if d1["agente"] != "ara160" || d1["treino"] != d2["treino"] {
		t.Fatal("demo não determinística")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.HasPrefix(GraficoSVG(), "<svg") {
		t.Fatal("gráfico não determinístico")
	}
}
