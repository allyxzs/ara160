package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

const uso = `ARA 160 · Digitação Fluente — velocidade e precisão no teclado

Uso:
  ara160 demo                      demonstração determinística offline
  ara160 avaliar <treino.json>     avalia {"alvo","digitado","segundos"}
  ara160 texto [nível]             mostra um texto de treino
  ara160 grafico [arquivo]         gera o grafico.svg (padrão: assets/grafico.svg)
  ara160 serve                     sobe a página em http://127.0.0.1:1600
  ara160 --version
`

func imprimirJSON(valor any) {
	dados, _ := json.MarshalIndent(valor, "", "  ")
	fmt.Println(string(dados))
}

func main() {
	args := os.Args[1:]
	cmd := "ajuda"
	if len(args) > 0 {
		cmd = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}
	codigo := 0
	switch {
	case cmd == "--version":
		fmt.Println("ara160 " + versao)
	case cmd == "demo":
		imprimirJSON(Demo())
	case cmd == "avaliar" && len(resto) > 0:
		conteudo, err := os.ReadFile(resto[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "não consegui ler o arquivo:", err)
			codigo = 1
			break
		}
		var pedido struct {
			Alvo     string  `json:"alvo"`
			Digitado string  `json:"digitado"`
			Segundos float64 `json:"segundos"`
		}
		if err := json.Unmarshal(conteudo, &pedido); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			codigo = 1
			break
		}
		resultado, err := Avaliar(pedido.Alvo, pedido.Digitado, pedido.Segundos)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			codigo = 1
			break
		}
		imprimirJSON(resultado)
	case cmd == "texto":
		nivel := ""
		if len(resto) > 0 {
			nivel = resto[0]
		}
		t := TextoPorNivel(nivel)
		fmt.Printf("%s · %s\n%s\n", t.Nivel, t.Titulo, t.Texto)
	case cmd == "grafico":
		destino := "assets/grafico.svg"
		if len(resto) > 0 {
			destino = resto[0]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "não consegui escrever:", err)
			codigo = 1
			break
		}
		fmt.Println("gráfico gerado em", destino)
	case cmd == "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, "servidor falhou:", err)
			codigo = 1
		}
	case cmd == "ajuda" || cmd == "-h" || cmd == "--help":
		fmt.Print(uso)
	default:
		fmt.Fprint(os.Stderr, uso)
		codigo = 2
	}
	os.Exit(codigo)
}
