.PHONY: build test test-short test-e2e test-all test-cover bench run docker-build docker-run docker-up docker-down lint clean help

# Variables
APP_NAME := order-packs
BINARY := bin/server
GO := go
DOCKER_IMAGE := order-packs

# Default target
.DEFAULT_GOAL := help

## build: Build the binary
build:
	@mkdir -p $(dir $(BINARY))
	$(GO) build -o $(BINARY) ./cmd/api

## test: Run unit tests (excludes e2e)
test:
	$(GO) test ./... -v

## test-short: Run unit tests without verbose
test-short:
	$(GO) test ./...

## test-e2e: Run end-to-end tests
test-e2e:
	$(GO) test ./... -tags=e2e -v

## test-all: Run all tests (unit + e2e)
test-all:
	$(GO) test ./... -tags=e2e -v

## test-cover: Run tests with coverage
test-cover:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## bench: Run benchmarks
bench:
	$(GO) test ./internal/packer -bench=. -benchmem

## run: Run the application
run:
	$(GO) run ./cmd/api

## docker-build: Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE) .

## docker-run: Run Docker container
docker-run: docker-build
	docker run --rm -p 8080:8080 -e PORT=8080 $(DOCKER_IMAGE)

## docker-up: Start with docker compose
docker-up:
	docker compose up --build

## docker-down: Stop docker compose
docker-down:
	docker compose down

## lint: Run golangci-lint (install: https://golangci-lint.run/usage/install/)
lint:
	golangci-lint run ./...

## clean: Remove build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
