.PHONY: build run test lint fmt tidy generate-sqlc help

BINARY := bin/signalroom-api
PKG    := ./cmd/server

help:
	@echo ""
	@echo "  signalroom/api — build targets"
	@echo ""
	@echo "  make build          Build the API binary"
	@echo "  make run            Run locally (requires infra to be up)"
	@echo "  make test           Run all tests with race detector"
	@echo "  make test-short     Run tests without -race (faster)"
	@echo "  make lint           golangci-lint"
	@echo "  make fmt            gofmt -w"
	@echo "  make tidy           go mod tidy"
	@echo "  make migrate        Run goose UP"
	@echo "  make migrate-down   Roll back one migration"
	@echo ""

build:
	CGO_ENABLED=1 go build -ldflags="-s -w" -o $(BINARY) $(PKG)

run: build
	SERVER_ENV=development ./$(BINARY)

test:
	go test ./... -v -race -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -5

test-short:
	go test ./... -v -count=1

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .
	goimports -w .

tidy:
	go mod tidy

# ── Migrations ────────────────────────────────────────────────────────────────
DB_URL ?= postgres://signalroom:signalroom@localhost:5432/signalroom?sslmode=disable
GOOSE  := go run github.com/pressly/goose/v3/cmd/goose

migrate:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" up

migrate-status:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" status

migrate-down:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" down

migrate-reset:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" reset

# ── Utilities ────────────────────────────────────────────────────────────────
vet:
	go vet ./...

clean:
	rm -rf bin/ coverage.out
