.PHONY: all build clean test lint run dev help

# Variables
APP_NAME := handoff-med-sys
MAIN_MEDICAL_RECORD := ./cmd/medical-record
MAIN_MEDICAL_AFFAIRS := ./cmd/medical-affairs
BIN_DIR := ./bin
GO := go
GOFLAGS := -v

# Build version info
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Default target
all: build

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## build: Build all services
build: build-medical-record build-medical-affairs

## build-medical-record: Build medical record service
build-medical-record:
	@echo "Building medical-record service..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/medical-record $(MAIN_MEDICAL_RECORD)

## build-medical-affairs: Build medical affairs service
build-medical-affairs:
	@echo "Building medical-affairs service..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/medical-affairs $(MAIN_MEDICAL_AFFAIRS)

## run-medical-record: Run medical record service
run-medical-record:
	$(GO) run $(MAIN_MEDICAL_RECORD)

## run-medical-affairs: Run medical affairs service
run-medical-affairs:
	$(GO) run $(MAIN_MEDICAL_AFFAIRS)

## test: Run all tests
test:
	$(GO) test -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## lint: Run linter
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

## fmt: Format code
fmt:
	$(GO) fmt ./...
	@which goimports > /dev/null || go install golang.org/x/tools/cmd/goimports@latest
	goimports -w .

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html

## deps: Download dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy

## migrate-up: Run database migrations up
migrate-up:
	@which migrate > /dev/null || (echo "Installing golang-migrate..." && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	migrate -path ./migrations -database "$(DATABASE_URL)" up

## migrate-down: Run database migrations down
migrate-down:
	migrate -path ./migrations -database "$(DATABASE_URL)" down

## migrate-create: Create a new migration (usage: make migrate-create name=create_users)
migrate-create:
	migrate create -ext sql -dir ./migrations -seq $(name)

## docker-build: Build Docker images
docker-build:
	docker build -t $(APP_NAME)-medical-record:$(VERSION) -f deployments/docker/Dockerfile.medical-record .
	docker build -t $(APP_NAME)-medical-affairs:$(VERSION) -f deployments/docker/Dockerfile.medical-affairs .

## docker-up: Start services with docker-compose
docker-up:
	docker-compose -f deployments/docker/docker-compose.yaml up -d

## docker-down: Stop services with docker-compose
docker-down:
	docker-compose -f deployments/docker/docker-compose.yaml down
