.PHONY: build format format-check lint

build:
	go build -o bin/ai-backend .

format:
	gofmt -w .

format-check:
	@test -z "$$(gofmt -l .)" || (echo "Code is not formatted. Run 'make format' to fix." && gofmt -l . && exit 1)

lint:
	staticcheck ./...
