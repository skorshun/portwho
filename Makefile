# Makefile — one place for everyday commands. CI runs the same targets.
# Explained target by target in docs/development/makefile.md.
# Run `make` or `make help` to list the targets.

BINARY  := portwho
# Version baked into the binary: the git tag, or the commit hash if there is no tag yet.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.DEFAULT_GOAL := help
.PHONY: help build test test-linux vet fmt lint check clean

help: ## Show this list
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-11s %s\n", $$1, $$2}'

build: ## Build bin/portwho
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/portwho

test: ## Run all tests with the race detector
	go test -race ./...

test-linux: ## Run tests in a Linux container (needed for /proc code on macOS)
	docker run --rm \
		-v "$(CURDIR)":/src -w /src \
		-v portwho-gocache:/root/.cache/go-build \
		-v portwho-gomod:/go/pkg/mod \
		golang:1 go test -race ./...

vet: ## go vet for this OS and for Linux
	go vet ./...
	GOOS=linux go vet ./...

fmt: ## Format all Go files in place
	gofmt -w .

lint: ## Run golangci-lint (install: brew install golangci-lint)
	golangci-lint run

check: vet lint test ## Everything CI checks — run before pushing

clean: ## Remove build output
	rm -rf bin/
