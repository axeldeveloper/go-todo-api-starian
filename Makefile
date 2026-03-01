.PHONY: test test-unit test-integration run build lint tidy


# Run all unit tests
test-unit:
	go test ./internal/... -v -race -count=1

# Run integration tests (requires database)
test-integration:
	go test ./tests/integration/... -v -race -count=1 -tags=integration

# Run all tests
test: test-unit

# Run the application locally
run:
	go run ./cmd/api

# Build the binary
build:
	CGO_ENABLED=0 go build -o ./bin/todo-api ./cmd/api

# Tidy modules
tidy:
	go mod tidy

# Lint (requires golangci-lint)
lint:
	golangci-lint run ./...

# Start postgres via Docker Compose
infra-up-db:
	docker-compose up -d postgres

# Start api via Docker Compose
infra-up-api:
	docker-compose up -d api

# Stop dependencies
infra-down:
	docker-compose down

# Full local stack
up:
	docker compose up --build

doc:
	swag init -g ./cmd/api/main.go -o ./docs

dcb:
	docker build -t todo-api .