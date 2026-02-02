.PHONY: build build-prod dev test format format-check lint sqlc migrate-up migrate-down migrate-create tools db-setup

# Build
build:
	go build -o bin/ai-backend .

build-prod:
	go build -ldflags="-s -w" -trimpath -o bin/ai-backend .

# Development
dev:
	go run .

# Test
test:
	go test -v ./...

# Code formatting
format:
	gofmt -w .

format-check:
	@test -z "$$(gofmt -l .)" || (echo "Code is not formatted. Run 'make format' to fix." && gofmt -l . && exit 1)

lint:
	staticcheck ./...

# Database tools
sqlc:
	sqlc generate

migrate-up:
	migrate -path db/migrations -database "$${DATABASE_URL}" up

migrate-down:
	migrate -path db/migrations -database "$${DATABASE_URL}" down 1

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir db/migrations -seq $$name

# Install development tools
tools:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Database setup (generate code)
db-setup: sqlc
	@echo "Database setup complete. Run the application to apply migrations automatically."
