STEP ?= -all

SWAG_CMD = swag init -d ./cmd/http/,./ -o docs --ot go,json,yaml --pd true

run:
	go run cmd/http/main.go

migrate:
	SQL_COMMAND=$(NAME) docker compose -f docker-compose-migrate.yml run --rm migrate

migrate.up:
	docker compose -f docker-compose-migrate.yml run --rm migrate-up
	
migrate.down:
	MIGRATION_STEP=$(STEP) docker compose -f docker-compose-migrate.yml run --rm migrate-down

seed:
	@echo "🌱 Running database seeder..."
	docker compose -f docker-compose-migrate.yml run --rm migrate-up

seed.down:
	@echo "🗑️ Removing seeded data..."
	MIGRATION_STEP=1 docker compose -f docker-compose-migrate.yml run --rm migrate-down

swag:
	@echo "🚀 Generating Swagger docs..."
	$(SWAG_CMD)

mock:
	@echo "🔧 Generating mocks..."
	@chmod +x ./scripts/generate-mock.sh
	@./scripts/generate-mock.sh

mock.install:
	@echo "📦 Installing mockgen..."
	go install go.uber.org/mock/mockgen@latest

clean.mock:
	@echo "🧹 Cleaning up mock files..."
	@rm -rf mocks/

# Testing commands
test:
	@echo "🧪 Running unit tests..."
	go test ./internal/usecase/... -v

test.coverage:
	@echo "📊 Running tests with coverage..."
	go test ./internal/usecase/... -cover -v

test.coverage.report:
	@echo "📈 Generating coverage report..."
	go test ./internal/usecase/... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test.coverage.func:
	@echo "📋 Function-level coverage report..."
	go test ./internal/usecase/... -coverprofile=coverage.out
	go tool cover -func=coverage.out

test.race:
	@echo "🏁 Running tests with race detection..."
	go test -race ./internal/usecase/...