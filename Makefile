.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara160-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara160 demo

grafico:
	./bin/ara160 grafico assets/grafico.svg

serve:
	./bin/ara160 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara160 grafico grafico-check.svg
	diff assets/grafico.svg grafico-check.svg
	rm -f grafico-check.svg
	./bin/ara160 demo > /dev/null
	./bin/ara160 avaliar exemplo/treino.json > /dev/null

clean:
	rm -f bin/.ara160-bin
