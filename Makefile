.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1088-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1088 demo
grafico:
	./bin/ara1088 grafico assets/grafico.svg
serve:
	./bin/ara1088 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1088 grafico /tmp/ara1088-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1088-grafico-check.svg
	./bin/ara1088 demo > /dev/null
	./bin/ara1088 assess exemplo/trechos.json > /dev/null
clean:
	rm -f bin/.ara1088-bin
