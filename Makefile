.PHONY: help build run install test test-race test-integration test-short vet fmt clean tidy

BINARY      := doc-serve-mcp
CMD         := ./cmd/server
CONFIG      := configs/config.yaml
BUILD_DIR   := bin
GO          ?= go
LDFLAGS     :=

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z0-9_.-]+:.*##/ {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the server binary to bin/
	@mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(CMD)

run: build ## Build and run the server with CONFIG
	$(BUILD_DIR)/$(BINARY) -config $(CONFIG)

install: ## Install the binary to GOPATH/bin
	$(GO) install $(CMD)

test: ## Run all tests
	$(GO) test ./...

test-race: ## Run all tests with the race detector
	$(GO) test ./... -race -count=1

test-short: ## Run unit tests only (skip slow integration tests)
	$(GO) test ./... -short -count=1

test-integration: ## Run integration tests verbosely
	$(GO) test ./test/... -v -count=1

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go source files
	$(GO) fmt ./...

tidy: ## Tidy module dependencies
	$(GO) mod tidy

clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR)
