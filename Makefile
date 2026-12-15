.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara668-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara668 demo

grafico:
	./bin/ara668 grafico assets/grafico.svg

serve:
	./bin/ara668 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara668 grafico /tmp/ara668-grafico-check.svg
	diff assets/grafico.svg /tmp/ara668-grafico-check.svg
	./bin/ara668 demo > /dev/null
	./bin/ara668 analisar exemplo/avaliacoes-exemplo.json > /dev/null

clean:
	rm -f bin/.ara668-bin
