.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara894-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara894 demo

grafico:
	./bin/ara894 grafico assets/grafico.svg

serve:
	./bin/ara894 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara894 demo > /dev/null
	./bin/ara894 plano exemplo/paisagem.json > /dev/null
	./bin/ara894 grafico /tmp/ara894-grafico-check.svg
	diff assets/grafico.svg /tmp/ara894-grafico-check.svg

clean:
	rm -f bin/.ara894-bin
