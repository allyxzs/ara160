package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 1600

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

// NovoMux monta as rotas locais do ARA 160.
func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara160", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, Demo())
	})
	mux.HandleFunc("/api/textos", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"textos": Textos})
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var pedido struct {
			Alvo     string  `json:"alvo"`
			Digitado string  `json:"digitado"`
			Segundos float64 `json:"segundos"`
		}
		if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
			return
		}
		resultado, err := Avaliar(pedido.Alvo, pedido.Digitado, pedido.Segundos)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina())
	})
	return mux
}

func Serve() error {
	fmt.Printf("ARA 160 · Digitação Fluente em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), NovoMux())
}
