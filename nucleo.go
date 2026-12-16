package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// TextoTreino é um texto de prática de digitação.
type TextoTreino struct {
	Nivel  string `json:"nivel"`
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
}

// Textos de treino em português, do aquecimento ao desafio.
var Textos = []TextoTreino{
	{"aquecimento", "Casa e rua", "a casa fica na rua calma perto da praca e do mercado"},
	{"aquecimento", "Manhã tranquila", "o sol nasce cedo e o cafe quente espera na mesa da cozinha"},
	{"intermediário", "Prática diária", "a pratica diaria transforma teclas em palavras e palavras em ideias claras"},
	{"intermediário", "Cidade viva", "quem caminha pela cidade observa lojas, onibus, pracas e gente apressada"},
	{"avançado", "Precisão primeiro", "velocidade sem precisao vira retrabalho; dedos calmos acertam mais e cansam menos"},
	{"avançado", "Ritmo constante", "manter ritmo constante vale mais que acelerar no comeco e tropecar no fim do texto"},
}

// Resultado de uma avaliação de digitação.
type Resultado struct {
	PPM               float64        `json:"ppm"`
	Precisao          float64        `json:"precisao_pct"`
	Corretos          int            `json:"caracteres_corretos"`
	Erros             int            `json:"erros"`
	TotalAlvo         int            `json:"caracteres_alvo"`
	TotalDigitado     int            `json:"caracteres_digitados"`
	Segundos          float64        `json:"segundos"`
	Nivel             string         `json:"nivel"`
	ErrosPorCaractere map[string]int `json:"erros_por_caractere,omitempty"`
}

// NivelPorPPM classifica a velocidade (palavras por minuto).
func NivelPorPPM(ppm float64) string {
	switch {
	case ppm < 20:
		return "iniciante"
	case ppm < 35:
		return "básico"
	case ppm < 50:
		return "intermediário"
	case ppm < 70:
		return "avançado"
	default:
		return "profissional"
	}
}

// Avaliar compara o digitado com o alvo, caractere a caractere.
// PPM usa a convenção clássica: 1 palavra = 5 caracteres corretos.
func Avaliar(alvo, digitado string, segundos float64) (Resultado, error) {
	if segundos <= 0 {
		return Resultado{}, fmt.Errorf("segundos deve ser maior que zero")
	}
	a := []rune(alvo)
	d := []rune(digitado)
	corretos, erros := 0, 0
	porCaractere := map[string]int{}
	for i, esperado := range a {
		if i < len(d) && d[i] == esperado {
			corretos++
		} else if i < len(d) {
			erros++
			porCaractere[string(esperado)]++
		}
	}
	if len(d) > len(a) {
		erros += len(d) - len(a)
	}
	precisao := 100.0
	if len(d) > 0 {
		precisao = float64(corretos) / float64(len(d)) * 100
	}
	ppm := (float64(corretos) / 5) / (segundos / 60)
	return Resultado{
		PPM:               math.Round(ppm*10) / 10,
		Precisao:          math.Round(precisao*10) / 10,
		Corretos:          corretos,
		Erros:             erros,
		TotalAlvo:         len(a),
		TotalDigitado:     len(d),
		Segundos:          segundos,
		Nivel:             NivelPorPPM(ppm),
		ErrosPorCaractere: porCaractere,
	}, nil
}

// TextoPorNivel devolve o primeiro texto do nível (ou o primeiro de todos).
func TextoPorNivel(nivel string) TextoTreino {
	for _, t := range Textos {
		if strings.EqualFold(t.Nivel, nivel) {
			return t
		}
	}
	return Textos[0]
}

// Faixas de referência de PPM para o gráfico e para a página.
var Faixas = []struct {
	Nome string
	PPM  int
}{
	{"Iniciante", 20}, {"Básico", 35}, {"Intermediário", 50},
	{"Avançado", 70}, {"Profissional", 90},
}

// Demo determinística offline: um treino fixo avaliado em 18 segundos.
func Demo() map[string]any {
	alvo := Textos[2].Texto
	digitado := "a pratica diaria transforma teclas em palavras e palavras em ideias claras"
	resultado, _ := Avaliar(alvo, digitado, 18)
	return map[string]any{
		"agente":          "ara160",
		"data_referencia": "2026-12-16",
		"textos_treino":   len(Textos),
		"treino":          Textos[2].Titulo,
		"resultado":       resultado,
		"dica":            "Precisão primeiro: corrija o ritmo antes de buscar velocidade.",
	}
}

// GraficoSVG desenha as faixas de referência de PPM (determinístico).
func GraficoSVG() string {
	var b strings.Builder
	altura := 100 + len(Faixas)*48
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`, altura, altura)
	fmt.Fprintf(&b, `<rect width="720" height="%d" rx="24" fill="#050805"/>`, altura)
	b.WriteString(`<text x="30" y="44" fill="#f7fee7" font-size="22" font-family="sans-serif" font-weight="bold">ARA 160 · Faixas de velocidade (PPM)</text>`)
	for i, faixa := range Faixas {
		y := 72 + i*48
		largura := faixa.PPM * 5
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="#ecfccb" font-size="15" font-family="sans-serif">%s</text>`, y+17, faixa.Nome)
		fmt.Fprintf(&b, `<rect x="170" y="%d" width="%d" height="26" rx="13" fill="#a3e635"/>`, y, largura)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#d9f99d" font-size="15" font-family="sans-serif">%d ppm</text>`, 182+largura, y+18, faixa.PPM)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// Teclas mais erradas, em ordem estável (para relatórios).
func PioresTeclas(r Resultado, limite int) []string {
	type par struct {
		tecla string
		n     int
	}
	pares := []par{}
	for tecla, n := range r.ErrosPorCaractere {
		pares = append(pares, par{tecla, n})
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].n != pares[j].n {
			return pares[i].n > pares[j].n
		}
		return pares[i].tecla < pares[j].tecla
	})
	saida := []string{}
	for i, p := range pares {
		if i >= limite {
			break
		}
		saida = append(saida, p.tecla)
	}
	return saida
}
