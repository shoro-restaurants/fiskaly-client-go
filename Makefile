.DEFAULT_GOAL := help
SHELL := /usr/bin/env bash

GO ?= go

.PHONY: help
help: ## List targets
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: gen
gen: ## Regenerate the client from the vendored spec
	@bash scripts/generate.sh

.PHONY: build
build: ## Compile all packages
	$(GO) build ./...

.PHONY: test
test: ## Run tests with the race detector and coverage
	$(GO) test -race -count=1 -coverprofile=coverage.txt ./...

.PHONY: cover
cover: test ## Show coverage by function (excludes generated code)
	@$(GO) tool cover -func=coverage.txt | grep -v '/genapi/'

.PHONY: vet
vet: ## Run go vet
	$(GO) vet ./...

.PHONY: fmt
fmt: ## Format non-generated Go files
	@gofmt -w $$(git ls-files '*.go' | grep -v '\.gen\.go$$')

.PHONY: lint
lint: ## Run golangci-lint (must be installed)
	golangci-lint run

.PHONY: tidy
tidy: ## Tidy go.mod/go.sum
	$(GO) mod tidy

.PHONY: check
check: build vet test ## Build, vet, and test (the CI gate)
