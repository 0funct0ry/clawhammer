# Project variables
BINARY_NAME=clawhammer
BIN_DIR=bin
PKG=github.com/0funct0ry/clawhammer/cmd

# Versioning
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_TIME ?= $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# Go tools
GO=go
export CGO_ENABLED=0
GOBUILD=$(GO) build -tags embedui
GOCLEAN=$(GO) clean
GOTEST=$(GO) test
GOVET=$(GO) vet
GOFMT=$(GO) fmt
GOLINT=golangci-lint

# Linker flags
LDFLAGS=-ldflags "-X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).BuildTime=$(BUILD_TIME)"

.PHONY: all web web-size build clean test vet fmt lint help dev schema check-no-exec check-layout check hermetic

all: help

## web: Install deps and build the web UI into web/dist
web:
	cd web && pnpm install && pnpm build

## dev: Run the Go server and the Vite dev server (proxying /api)
dev:
	@(cd web && pnpm dev) & $(GO) run main.go server -l 127.0.0.1:7420

## schema: Regenerate JSON Schema and OpenAPI goldens (stub until M12)
schema:
	@echo "schema: nothing to generate yet"

## check-no-exec: Fail if os/exec is imported outside the shell executor
check-no-exec:
	@$(GO) run ./tools/checknoexec

## check-layout: Run the cmd/ layout and flag convention tests
check-layout:
	$(GOTEST) ./cmd -run 'Layout|MainShape|Flags'

## hermetic: Run TestHermetic in a distroless image with no git, shell or PATH (needs Docker)
hermetic:
	docker build -f Dockerfile.hermetic -t clawhammer-hermetic .
	docker run --rm clawhammer-hermetic

## check: All checks
check: check-no-exec check-layout

## web-size: Check the UI bundle budgets (initial JS <= 180 KB gzip, CodeMirror lazy chunk)
web-size: web
	@cd web && pnpm size

## build: Build the binary (run `make web` first to embed the UI)
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) main.go

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BIN_DIR)

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## fmt: Run go fmt
fmt:
	@echo "Running go fmt..."
	$(GOFMT) ./...

## lint: Run linter
lint:
	@echo "Running web linter (no mock imports in shipped screens)..."
	@cd web && pnpm lint
	@echo "Running linter..."
	@if command -v $(GOLINT) >/dev/null 2>&1; then \
		$(GOLINT) run; \
	else \
		echo "golangci-lint not found, running go fmt as fallback..."; \
		$(GO) fmt ./...; \
	fi

## help: Display this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## [a-zA-Z_-]+: .*' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ": "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' | sed 's/## //'
