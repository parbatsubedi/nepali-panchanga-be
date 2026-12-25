run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -race ./...

lint:
	go vet ./...
	test -z "$$(gofmt -l .)"

up:
	docker compose up -d --build --wait

down:
	docker compose down

logs:
	docker compose logs -f api

.PHONY: run build test lint up down logs
