# ARA 160 · Digitação Fluente

![Demonstração do ARA 160 com o PPM subindo ao digitar](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 160 — teclado em neon lima">

**Velocidade e precisão no teclado, com o PPM em número enorme.**

Agente local e privado da família ARA (Fundamentos & Aprendizado), em Go só
com a biblioteca padrão: teste de digitação com precisão ao vivo, teclado
desenhado que acende com as suas teclas, textos de treino em português por
nível e avaliação caractere a caractere — tudo na sua máquina.

## O que ele faz

- **Teste ao vivo** — o cronômetro começa na primeira tecla; PPM, precisão,
  tempo e nível atualizam em tempo real, com o texto alvo colorido
  (verde = acerto, vermelho sublinhado = erro).
- **Teclado herói** — teclado desenhado na página que acende a cada tecla.
- **6 textos de treino** — aquecimento, intermediário e avançado, em pílulas
  de navegação.
- **Avaliação completa** — PPM pela convenção clássica (1 palavra = 5
  caracteres corretos), precisão, erros e quais caracteres você mais erra.
- **Faixas de referência** — iniciante (<20 ppm) a profissional (≥70 ppm).

## Demonstração (saída real, determinística e offline)

```console
$ ./bin/ara160 demo
{
  "agente": "ara160",
  "data_referencia": "2026-12-16",
  "dica": "Precisão primeiro: corrija o ritmo antes de buscar velocidade.",
  "resultado": {
    "ppm": 49.3,
    "precisao_pct": 100,
    "caracteres_corretos": 74,
    "erros": 0,
    "caracteres_alvo": 74,
    "caracteres_digitados": 74,
    "segundos": 18,
    "nivel": "intermediário"
  },
  "textos_treino": 6,
  "treino": "Prática diária"
}
```

![Print da interface do ARA 160](assets/print.png)

![Gráfico das faixas de PPM, gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências.

```bash
./bin/ara160 demo                       # demonstração offline
./bin/ara160 avaliar exemplo/treino.json
./bin/ara160 texto avançado             # um texto de treino
./bin/ara160 grafico assets/grafico.svg
./bin/ara160 serve                      # http://127.0.0.1:1600
make test                               # go vet + go test
make check                              # testes + gráfico byte a byte + demo + exemplo
```

## API local (só 127.0.0.1:1600)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara160","porta":1600}` |
| `GET /api/demo` | a mesma demo determinística da CLI |
| `GET /api/textos` | os 6 textos de treino |
| `POST /api/avaliar` | `{"alvo":"casa","digitado":"casa","segundos":12}` → PPM, precisão, erros e nível |

## Privacidade

Servidor só em `127.0.0.1`, sem rede externa, CDN ou telemetria. O que você
digita não sai da máquina — nem para contar PPM.

## Testes

8 testes cobrindo avaliação perfeita e com erros, PPM, níveis, textos, demo e
gráfico determinísticos e o servidor (health, demo, página e POST). Rode
`make check` numa cópia limpa para conferir.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
