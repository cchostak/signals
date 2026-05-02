.PHONY: up down restart logs seed test test-api test-flink lint fmt build clean help

# ─── Colours ────────────────────────────────────────────────────────────────────
CYAN  := \033[36m
RESET := \033[0m
BOLD  := \033[1m

## Default target
help:
	@echo ""
	@echo "  $(BOLD)SignalRoom$(RESET) — development targets"
	@echo ""
	@echo "  $(CYAN)make up$(RESET)          Bring up the full local stack (Docker Compose)"
	@echo "  $(CYAN)make down$(RESET)        Tear down all services"
	@echo "  $(CYAN)make restart$(RESET)     Restart all services"
	@echo "  $(CYAN)make logs$(RESET)        Tail logs from all services"
	@echo "  $(CYAN)make seed$(RESET)        Send fake Prometheus alerts to test ingestion"
	@echo "  $(CYAN)make test$(RESET)        Run all tests (Go + Flink Python)"
	@echo "  $(CYAN)make test-api$(RESET)    Run Go API tests only"
	@echo "  $(CYAN)make test-flink$(RESET)  Run Flink Python job unit tests only"
	@echo "  $(CYAN)make lint$(RESET)        Lint all code"
	@echo "  $(CYAN)make fmt$(RESET)         Format all code"
	@echo "  $(CYAN)make build$(RESET)       Build all Docker images"
	@echo "  $(CYAN)make clean$(RESET)       Remove containers, volumes, and build artifacts"
	@echo "  $(CYAN)make migrate$(RESET)     Run DB migrations (requires running postgres)"
	@echo "  $(CYAN)make postmortem$(RESET)  Export latest incident postmortem to ./postmortem.md"
	@echo ""

# ─── Docker Compose ─────────────────────────────────────────────────────────────
COMPOSE_FILE := deploy/docker-compose.yml

up:
	@echo "$(CYAN)▶ Starting SignalRoom local stack...$(RESET)"
	docker compose -f $(COMPOSE_FILE) up -d --build
	@echo ""
	@echo "  $(BOLD)Services:$(RESET)"
	@echo "  API         → http://localhost:8088"
	@echo "  Web         → http://localhost:3000"
	@echo "  Kafka UI    → http://localhost:8080"
	@echo "  Flink UI    → http://localhost:8081"
	@echo "  etcd        → localhost:2379"
	@echo "  PostgreSQL  → localhost:5432"
	@echo ""

down:
	docker compose -f $(COMPOSE_FILE) down

restart:
	docker compose -f $(COMPOSE_FILE) restart

logs:
	docker compose -f $(COMPOSE_FILE) logs -f

logs-%:
	docker compose -f $(COMPOSE_FILE) logs -f $*

# ─── Database ────────────────────────────────────────────────────────────────────
migrate:
	@echo "$(CYAN)▶ Running DB migrations...$(RESET)"
	cd api && go run github.com/pressly/goose/v3/cmd/goose \
		-dir migrations postgres \
		"postgres://signalroom:signalroom@localhost:5432/signalroom?sslmode=disable" up

migrate-status:
	cd api && go run github.com/pressly/goose/v3/cmd/goose \
		-dir migrations postgres \
		"postgres://signalroom:signalroom@localhost:5432/signalroom?sslmode=disable" status

migrate-reset:
	cd api && go run github.com/pressly/goose/v3/cmd/goose \
		-dir migrations postgres \
		"postgres://signalroom:signalroom@localhost:5432/signalroom?sslmode=disable" reset

# ─── Testing ─────────────────────────────────────────────────────────────────────
test: test-api test-flink

test-api:
	@echo "$(CYAN)▶ Running Go API tests...$(RESET)"
	cd api && go test ./... -v -race -coverprofile=coverage.out
	cd api && go tool cover -func=coverage.out

test-flink:
	@echo "$(CYAN)▶ Running Flink job tests...$(RESET)"
	cd flink && pip install -r requirements.txt -q && pytest jobs/ -v

# ─── Code Quality ────────────────────────────────────────────────────────────────
lint:
	@echo "$(CYAN)▶ Linting Go...$(RESET)"
	cd api && golangci-lint run ./...
	@echo "$(CYAN)▶ Linting Python (Flink jobs)...$(RESET)"
	cd flink && ruff check jobs/
	@echo "$(CYAN)▶ Linting Next.js...$(RESET)"
	cd web && npm run lint

fmt:
	@echo "$(CYAN)▶ Formatting Go...$(RESET)"
	cd api && gofmt -w .
	@echo "$(CYAN)▶ Formatting Python...$(RESET)"
	cd flink && ruff format jobs/
	@echo "$(CYAN)▶ Formatting Next.js...$(RESET)"
	cd web && npm run format

# ─── Build ───────────────────────────────────────────────────────────────────────
build:
	@echo "$(CYAN)▶ Building Docker images...$(RESET)"
	docker compose -f $(COMPOSE_FILE) build

build-api:
	cd api && go build -o bin/signalroom-api ./cmd/server

build-web:
	cd web && npm run build

# ─── Dev Utilities ───────────────────────────────────────────────────────────────
seed:
	@echo "$(CYAN)▶ Seeding with fake alerts...$(RESET)"
	bash scripts/seed_alerts.sh

postmortem:
	@echo "$(CYAN)▶ Exporting latest incident postmortem...$(RESET)"
	bash scripts/postmortem_export.sh

# ─── Cleanup ─────────────────────────────────────────────────────────────────────
clean:
	@echo "$(CYAN)▶ Removing containers, volumes and build artifacts...$(RESET)"
	docker compose -f $(COMPOSE_FILE) down -v --remove-orphans
	rm -f api/bin/signalroom-api api/coverage.out
	rm -rf web/.next web/out
	@echo "Done."
