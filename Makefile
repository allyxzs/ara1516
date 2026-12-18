.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1516-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1516 demo
grafico:
	./bin/ara1516 grafico assets/grafico.svg
serve:
	./bin/ara1516 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1516 grafico /tmp/ara1516-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1516-grafico-check.svg
	./bin/ara1516 demo > /dev/null
	./bin/ara1516 score exemplo/profile.json > /dev/null
clean:
	rm -f bin/.ara1516-bin
