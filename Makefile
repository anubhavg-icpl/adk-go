.PHONY: build run web clean test deps help

# Default target
help:
	@echo "ADK Go Multi-Agent System"
	@echo ""
	@echo "Usage:"
	@echo "  make build    - Build the binary"
	@echo "  make run      - Run in CLI mode"
	@echo "  make web      - Run with web UI (http://localhost:8080)"
	@echo "  make deps     - Install dependencies"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make test     - Run tests"
	@echo ""

# Build the binary
build:
	go build -o bin/adk-agent .

# Run in CLI mode
run:
	@if [ -f .env ]; then source .env; fi && go run agent.go

# Run with web UI
web:
	@if [ -f .env ]; then source .env; fi && go run agent.go web api webui

# Install dependencies
deps:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Run tests
test:
	go test -v ./...
