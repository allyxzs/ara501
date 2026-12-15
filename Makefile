.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara501-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara501 demo

grafico:
	./bin/ara501 grafico assets/grafico.svg

serve:
	./bin/ara501 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara501 grafico /tmp/ara501-grafico-check.svg
	diff assets/grafico.svg /tmp/ara501-grafico-check.svg
	./bin/ara501 demo > /dev/null

clean:
	rm -f bin/.ara501-bin
