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

.PHONY: check-schema all web web-size web-contrast e2e e2e-functional e2e-update build clean test vet fmt lint help dev schema check-no-exec check-layout check hermetic bench ci ci-tools ci-docker

all: help

## web: Install deps and build the web UI into web/dist
web:
	cd web && pnpm install && pnpm build

## dev: Run the Go server and the Vite dev server (proxying /api)
dev:
	@(cd web && pnpm dev) & $(GO) run main.go server -l 127.0.0.1:7420

## schema: Regenerate the Pipeline JSON Schema (embedded copy and docs copy)
schema:
	@$(GO) run ./internal/pipeline/schemagen/gen internal/pipeline/schema/pipeline-v1.json docs/public/schema/pipeline-v1.json

## check-schema: Fail if the committed schema differs from a fresh generation
check-schema: schema
	@git diff --exit-code -- internal/pipeline/schema docs/public/schema

## openapi: Regenerate the OpenAPI golden file
openapi:
	UPDATE_GOLDEN=1 $(GOTEST) ./internal/http/api -run OpenAPIGolden

## check-openapi: Fail on OpenAPI drift or on any /api/v1 route missing from the registry
check-openapi:
	$(GOTEST) ./internal/http/api ./internal/app -run 'OpenAPI'

## docs-api: Regenerate the REST API, Events & Webhooks and Error rule codes pages
docs-api:
	@$(GO) run ./internal/docsgen

## check-docs-api: Fail if the generated reference pages are stale
check-docs-api:
	$(GOTEST) ./internal/docsgen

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

## bench: Footprint benchmarks of SPEC §20.4 (fail over budget; BENCH_PUSH_MB=1024 for the full push test)
bench:
	CGO_ENABLED=0 CLAWHAMMER_BENCH=1 $(GOTEST) ./internal/bench -run TestFootprint -count=1 -v -timeout 40m

## check: All checks
check: check-no-exec check-layout check-openapi check-docs-api

## web-size: Check the UI bundle budgets (initial JS <= 195 KB gzip, CodeMirror lazy chunk)
web-size: web
	@cd web && pnpm size

## e2e: Run the older Playwright e2e specs and the M10.7 conformance suites (visual, axe, keyboard, performance); needs `make web build`
e2e:
	cd web && pnpm e2e && pnpm conformance

## e2e-functional: Run only the functional Playwright specs, as the e2e job in CI does (conformance runs on demand in conformance.yml); needs `make web build`
e2e-functional:
	cd web && pnpm e2e

PLAYWRIGHT_IMAGE ?= mcr.microsoft.com/playwright:v1.65.1-noble

## e2e-update: Rewrite the visual regression baselines in the Playwright image CI uses (needs Docker)
e2e-update: web
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -tags embedui $(LDFLAGS) -o bin/clawhammer main.go
	docker run --rm --platform linux/amd64 --ipc=host -e CI=1 -v "$(CURDIR)":/src -w /src/web $(PLAYWRIGHT_IMAGE) \
		node node_modules/@playwright/test/cli.js test -c playwright.conformance.config.ts --update-snapshots=changed visual
	@# Check the new baselines against a fresh server: a screen that differs between two runs is not deterministic and
	@# would fail CI at random, so fix its data (frozen clock, no background probes, data-volatile) before committing.
	docker run --rm --platform linux/amd64 --ipc=host -e CI=1 -v "$(CURDIR)":/src -w /src/web $(PLAYWRIGHT_IMAGE) \
		node node_modules/@playwright/test/cli.js test -c playwright.conformance.config.ts visual
	$(MAKE) build

## web-contrast: WCAG 2.2 AA contrast check over web/src/styles/tokens.css, both themes
web-contrast:
	@cd web && pnpm contrast

## build: Build the web UI, then the binary with that UI embedded
build: web
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) main.go

## clean: Remove the binary and the built web UI (web/dist keeps its .gitkeep so the Go embed still compiles)
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BIN_DIR)
	find web/dist -mindepth 1 ! -name .gitkeep -delete
	touch web/dist/.gitkeep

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

## ci-tools: Verify local tool versions match the ones pinned in .github/workflows/ci.yml
CI_PNPM_MAJOR=11
CI_NODE_MAJOR=22
CI_GOLANGCI=2.15
CI_GOLANGCI_FULL=v2.15.0
CI_TOOLS_DIR=$(CURDIR)/bin/tools
# Prefer Homebrew's keg-only node@$(CI_NODE_MAJOR) and the pinned golangci-lint in bin/tools over whatever is first on PATH.
ci ci-tools: export PATH := $(CI_TOOLS_DIR):/opt/homebrew/opt/node@$(CI_NODE_MAJOR)/bin:$(PATH)
ci-tools:
	@[ -x $(CI_TOOLS_DIR)/golangci-lint ] || GOBIN=$(CI_TOOLS_DIR) $(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(CI_GOLANGCI_FULL)
	@pnpm -v 2>/dev/null | grep -q '^$(CI_PNPM_MAJOR)\.' || { echo "ci: need pnpm $(CI_PNPM_MAJOR).x (have: $$(pnpm -v 2>/dev/null || echo none))"; exit 1; }
	@node -v 2>/dev/null | grep -q '^v$(CI_NODE_MAJOR)\.' || { echo "ci: need Node $(CI_NODE_MAJOR).x (have: $$(node -v 2>/dev/null || echo none))"; exit 1; }
	@golangci-lint version 2>/dev/null | grep -q 'version v\{0,1\}$(CI_GOLANGCI)\.' || { echo "ci: need golangci-lint v$(CI_GOLANGCI).x (have: $$(golangci-lint version 2>/dev/null || echo none))"; exit 1; }
	@[ -n "$$CLAWHAMMER_TEST_POSTGRES_URL" ] || echo "ci: warning: CLAWHAMMER_TEST_POSTGRES_URL is unset; Postgres store tests will not run as in CI"

## ci: Run the same steps as the GitHub Actions check and e2e jobs; conformance suites stay on demand (see also ci-docker)
ci: ci-tools web
	pnpm -C web lint
	pnpm -C web test
	pnpm -C web size
	pnpm -C web contrast
	$(MAKE) test
	$(CI_TOOLS_DIR)/golangci-lint run
	$(MAKE) check-layout
	$(MAKE) build
	pnpm -C web exec playwright install --with-deps chromium
	$(MAKE) e2e-functional

## ci-docker: Run the docker job (needs a Docker/Podman daemon)
ci-docker:
	$(GO) test -tags docker -count=1 ./internal/runner/...

## help: Display this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## [a-zA-Z_-]+: .*' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ": "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' | sed 's/## //'
