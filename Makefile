-include .env

export CGO_ENABLED ?= 1
export GOOS = $(shell go env GOOS)

GOTESTSUM_VERSION = 1.9.0
GOLANGCI_VERSION = 1.62.0
BASE_DIRS = .
ROOT_DIR := $(shell pwd)

dev:
	@echo "Starting development servers..."
	@trap 'kill 0' SIGINT; \
	bash ./scripts/run.sh core dev & \
	pnpm dev & \
	wait

run:
	@echo "Starting servers..."
	@trap 'kill 0' SIGINT; \
	bash ./scripts/run.sh core & \
	pnpm start & \
	wait

run-api:
	bash ./scripts/run.sh core

dev-api:
	bash ./scripts/run.sh core dev

migrate-up:
	goose -s -v -dir schema/postgres/migrations postgres "postgresql://postgres:postgres@localhost:5432/mini_evv" up

migrate-down:
	goose -s -v -dir schema/postgres/migrations postgres "postgresql://postgres:postgres@localhost:5432/mini_evv" down

tidy:
	@MODULE_DIRS=$$(find $(BASE_DIRS) -type d \( -name '.go' -o -name '.go-cache' \) -prune -o -name 'go.mod' -exec dirname {} \; | sort -u); \
	for dir in $$MODULE_DIRS; do \
	   echo "go mod tidy: $$dir"; \
	   (cd $$dir && go mod tidy) || exit 1; \
	done

download:
	@MODULE_DIRS=$$(find $(BASE_DIRS) -type d \( -name '.go' -o -name '.go-cache' \) -prune -o -name 'go.mod' -exec dirname {} \; | sort -u); \
	for dir in $$MODULE_DIRS; do \
	   echo "go mod download: $$dir"; \
	   (cd $$dir && go mod download)  || exit 1; \
	done

lint: golangci-lint

golangci-lint:
	@echo "Installing golangci-lint..."
	CGO_ENABLED=0 go install github.com/golangci/golangci-lint/cmd/golangci-lint@v$(GOLANGCI_VERSION)

	@echo "Finding Go module directories..."
	@MODULE_DIRS=$$(find $(BASE_DIRS) -type d \( -name '.go' -o -name '.go-cache' \) -prune -o -name 'go.mod' -exec dirname {} \; | sort -u); \
	for dir in $$MODULE_DIRS; do \
		echo "[lint] golangci-lint: $$dir"; \
		(cd $$dir && golangci-lint run --timeout=5m) || { echo "Lint failed in $$dir"; exit 1; }; \
	done

test:
	@MODULE_DIRS=$$(find $(BASE_DIRS) -type d \( -name '.go' -o -name '.go-cache' \) -prune -o -name '*_test.go' -exec dirname {} \; | sort -u); \
	for dir in $$MODULE_DIRS; do \
	    echo "[test] go test: $$dir"; \
		(cd $$dir && \
		  go test -race -v ./...) || exit 1; \
	done
