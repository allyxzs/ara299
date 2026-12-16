.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara299-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara299 demo

grafico:
	./bin/ara299 grafico assets/grafico.svg

serve:
	./bin/ara299 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara299 grafico /tmp/ara299-grafico-check.svg
	diff assets/grafico.svg /tmp/ara299-grafico-check.svg
	./bin/ara299 demo > /dev/null
	./bin/ara299 buscar --arquivo exemplo/busca.json > /dev/null
	./bin/ara299 buscar comunidade > /dev/null

clean:
	rm -f bin/.ara299-bin
