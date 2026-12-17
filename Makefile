.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1204-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1204 demo
grafico:
	./bin/ara1204 grafico assets/grafico.svg
serve:
	./bin/ara1204 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1204 grafico /tmp/ara1204-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1204-grafico-check.svg
	./bin/ara1204 demo > /dev/null
	./bin/ara1204 simulate exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1204-bin
