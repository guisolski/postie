BINARY := bin/postie
PREFIX ?= $(shell test -d /usr/local/bin && echo /usr/local || echo /opt/homebrew)

.DEFAULT_GOAL := help

.PHONY: help build run test vet fmt lint tidy checks precommit install install-hooks uninstall clean

help: ## Show this help
	@echo "postie — Postman TUI. Available targets:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "} {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

build: ## Build the postie binary into ./bin
	go build -o $(BINARY) ./cmd/postie

run: build ## Build and run postie
	./$(BINARY)

install: build ## Install to $(PREFIX)/bin (auto-picks /opt/homebrew when /usr/local/bin is absent)
	install -m 0755 $(BINARY) $(PREFIX)/bin/postie

uninstall: ## Remove the installed binary from $(PREFIX)/bin
	rm -f $(PREFIX)/bin/postie

test: ## Run the test suite
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go code with gofmt
	gofmt -w internal/ cmd/ scripts/

lint: ## Run golangci-lint across all modules
	scripts/golangci-lint-modules.sh

tidy: ## Tidy go.mod / go.sum
	go mod tidy

checks: ## Run the custom decl-order and inline-comment checks
	go run ./scripts/check-decl-order $$(find internal cmd -name '*.go')
	go run ./scripts/check-no-inline-comments $$(find internal cmd -name '*.go')

precommit: ## Run all pre-commit hooks against every file
	pre-commit run --all-files

install-hooks: ## Install the git pre-commit hooks
	pre-commit install

clean: ## Remove build artifacts
	rm -rf bin
