.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1920-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1920 demo
grafico:
	./bin/ara1920 grafico assets/grafico.svg
serve:
	./bin/ara1920 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1920 grafico /tmp/ara1920-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1920-grafico-check.svg
	./bin/ara1920 demo > /dev/null
	./bin/ara1920 atlas exemplo/cortes.json > /dev/null
clean:
	rm -f bin/.ara1920-bin
