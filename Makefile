# Opens the encrypted values of .env for the one command it starts.
SEALED = go run ./cmd/api secrets run --

run: storage
	LOG_FILE=storage/logs/api.log $(SEALED) go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -race ./...

lint:
	go vet ./...
	test -z "$$(gofmt -l .)"

tunnel: storage
	$(SEALED) docker compose --profile tunnel up -d --build --wait

up: storage
	$(SEALED) docker compose up -d --build --wait

down:
	docker compose down

logs:
	docker compose logs -f api

# Make a registered account an administrator: make admin user=ram
admin:
	docker compose exec api /api role $(user) admin

.PHONY: run build test lint up down logs admin

# Account, messaging and call tests against a throwaway PostgreSQL (it is wiped).
test-db:
	docker run -d --rm --name puja-test-db -p 127.0.0.1:55432:5432 -e POSTGRES_PASSWORD=test postgres:17-alpine
	until docker exec puja-test-db pg_isready -h 127.0.0.1 -U postgres >/dev/null 2>&1; do sleep 1; done
	TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable go test -race -count=1 -p 1 ./tests/feature/calling ./tests/feature/location ./tests/feature/kundali; \
		status=$$?; docker stop puja-test-db >/dev/null; exit $$status

.PHONY: test-db

# Read a sealed value in your terminal: make show name=SMTP_PASSWORD (or all).
show:
	@go run ./cmd/api secrets show $(name)

# Encrypt the passwords and tokens in .env (ML-KEM-768 + AES-256-GCM).
encrypt:
	go run ./cmd/api secrets encrypt $(name)

# Where the logs are written. setgid keeps the files in your group, so you can read them.
storage:
	@mkdir -p storage/logs && chmod 2770 storage/logs

.PHONY: storage
