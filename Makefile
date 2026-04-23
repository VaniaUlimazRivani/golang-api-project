.PHONY: help run build test clean install-deps

help:
	@echo "Golang API Project - Available Commands"
	@echo "========================================"
	@echo "make run              - Run the application"
	@echo "make build            - Build the binary"
	@echo "make clean            - Clean build artifacts"
	@echo "make install-deps     - Install dependencies"
	@echo "make test             - Run tests"
	@echo "make fmt              - Format code"
	@echo "make lint             - Run linter"

run:
	@echo "Starting server..."
	go run cmd/main.go

build:
	@echo "Building binary..."
	go build -o golang-api cmd/main.go
	@echo "Binary created: golang-api"

test:
	@echo "Running tests..."
	go test ./...

clean:
	@echo "Cleaning..."
	rm -f golang-api
	go clean

install-deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Running linter..."
	golangci-lint run ./...

docker-build:
	@echo "Building Docker image..."
	docker build -t golang-api:latest .

docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env golang-api:latest
