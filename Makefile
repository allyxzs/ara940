.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara940-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara940 demo

grafico:
	./bin/ara940 grafico assets/grafico.svg

serve:
	./bin/ara940 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara940 grafico /tmp/ara940-grafico-check.svg
	diff assets/grafico.svg /tmp/ara940-grafico-check.svg
	./bin/ara940 demo > /dev/null
	./bin/ara940 avaliar exemplo/bateria.json > /dev/null

clean:
	rm -f bin/.ara940-bin
