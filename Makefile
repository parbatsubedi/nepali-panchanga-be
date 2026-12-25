run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -race ./...

lint:
	go vet ./...
	test -z "$$(gofmt -l .)"

.PHONY: run build test lint
