.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1144-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1144 demo
grafico:
	./bin/ara1144 grafico assets/grafico.svg
serve:
	./bin/ara1144 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1144 grafico /tmp/ara1144-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1144-grafico-check.svg
	./bin/ara1144 demo > /dev/null
	./bin/ara1144 plan exemplo/plano.json > /dev/null
clean:
	rm -f bin/.ara1144-bin
