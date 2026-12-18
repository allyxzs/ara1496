.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1496-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1496 demo
grafico:
	./bin/ara1496 grafico assets/grafico.svg
serve:
	./bin/ara1496 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1496 grafico /tmp/ara1496-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1496-grafico-check.svg
	./bin/ara1496 demo > /dev/null
	./bin/ara1496 plan exemplo/tubos.json > /dev/null
clean:
	rm -f bin/.ara1496-bin
