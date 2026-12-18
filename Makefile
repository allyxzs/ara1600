.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1600-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1600 demo
grafico:
	./bin/ara1600 grafico assets/grafico.svg
serve:
	./bin/ara1600 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1600 grafico /tmp/ara1600-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1600-grafico-check.svg
	./bin/ara1600 demo > /dev/null
	./bin/ara1600 plan exemplo/bancada.json > /dev/null
clean:
	rm -f bin/.ara1600-bin
