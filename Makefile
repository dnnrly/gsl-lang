# vi:syntax=make

.ONESHELL:
.DEFAULT_GOAL := help
SHELL := /bin/bash
.SHELLFLAGS = -ec

TMP_DIR?=./tmp
FUZZTIME ?= 30s
COVERAGE_MIN ?= 60
BASE_DIR=$(shell pwd)
MAKEFILE_ABSPATH := $(CURDIR)/$(word $(words $(MAKEFILE_LIST)),$(MAKEFILE_LIST))
MAKEFILE_RELPATH := $(call MAKEFILE_ABSPATH)

export GO111MODULE=on
export GOPROXY=https://proxy.golang.org
export PATH := $(BASE_DIR)/bin:$(PATH)

.PHONY: help
help: ## print help message
	@echo "Usage: make <command>"
	@echo
	@echo "Available commands are:"
	@grep -E '^\S[^:]*:.*?## .*$$' $(MAKEFILE_RELPATH) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-4s\033[36m%-30s\033[0m %s\n", "", $$1, $$2}'
	@echo

.PHONY: clean
clean:
	rm -rf $(TMP_DIR)

.PHONY: diagrams
diagrams: ## render the .svg diagrams committed for README display (needs mmdc + python3)
	./scripts/render-diagrams.sh

.PHONY: lint
lint: ## run linting
	golangci-lint run

.PHONY: test
test: ## run tests with coverage checks (fails if below COVERAGE_MIN)
	mkdir -p $(TMP_DIR)
	go test -run COMPILE_ONLY ./...
	go test -race -cover -count=1 -coverprofile=$(TMP_DIR)/coverage.txt ./...
	@echo "Coverage report generated at $(TMP_DIR)/coverage.txt"
	@$(MAKE) --no-print-directory coverage-check

.PHONY: coverage-check
coverage-check: ## fail if total Go coverage is below COVERAGE_MIN (default 60)
	@test -f "$(TMP_DIR)/coverage.txt" || { echo "error: $(TMP_DIR)/coverage.txt not found; run 'make test' first"; exit 1; }
	@total=$$(go tool cover -func="$(TMP_DIR)/coverage.txt" | awk '/^total:/{gsub(/%/,"",$$3); print $$3}'); \
	echo "Total coverage: $${total}% (minimum $(COVERAGE_MIN)%)"; \
	if awk "BEGIN{exit !($$total < $(COVERAGE_MIN))}"; then \
		echo "error: total coverage $${total}% is below the $(COVERAGE_MIN)% minimum"; \
		exit 1; \
	fi

.PHONY: test-typescript
test-typescript: ## run the TypeScript workspace tests (installs deps if needed; skips if npm is missing)
	@command -v npm >/dev/null 2>&1 || { echo "npm not found; skipping TypeScript tests"; exit 0; }
	cd implementations/typescript
	[ -d node_modules ] || npm install
	npm test

.PHONY: test-all
test-all: test test-typescript test-integration test-acceptance ## run every test suite (Go, TypeScript, integration, acceptance)

.PHONY: fuzz
fuzz: ## run a single fuzz test (set FUZZ to match a function, e.g. make fuzz FUZZ=FuzzParse; set FUZZTIME for duration; set PKG to target another package)
	go test -tags fuzz -fuzz=$(or $(FUZZ),.) -fuzztime=$(FUZZTIME) $(or $(PKG),./implementations/go)

.PHONY: fuzz-all
fuzz-all: ## run all fuzz tests sequentially (set FUZZTIME for per-test duration, e.g. make fuzz-all FUZZTIME=1m)
	@for f in $$(printf '%s\n' FuzzLexer FuzzParse FuzzRoundTrip FuzzGraphQuery FuzzQueryParse FuzzQueryExecute FuzzSequencePlantUML FuzzSequenceMermaid FuzzSequenceBoth FuzzLoadDialect | shuf); do \
		case $$f in FuzzQueryParse|FuzzQueryExecute) pkg=./implementations/go/query ;; FuzzSequence*) pkg=./cmd/gsl-diagram ;; FuzzLoadDialect) pkg=./implementations/go/dialect ;; *) pkg=./implementations/go ;; esac; \
		echo "=== fuzzing $$f for $(FUZZTIME) ==="; \
		go test -tags fuzz -fuzz=^$$f$$ -fuzztime=$(FUZZTIME) $$pkg; \
	done

.PHONY: test-integration
test-integration: build ## run integration tests (skip if tools missing)
	go test -tags integration -v ./cmd/gsl-diagram/... ./cmd/gsl-query/... ./cmd/gsl-dialect/...

.PHONY: test-integration-strict
test-integration-strict: build ## run integration tests (fail if tools missing)
	INTEGRATION_STRICT=1 go test -tags integration -v ./cmd/gsl-diagram/... ./cmd/gsl-query/... ./cmd/gsl-dialect/...

.PHONY: test-acceptance
test-acceptance: build ## run acceptance tests (BDD/godog feature tests)
	go test -v -tags acceptance ./test/...

.PHONY: build
build: ## build CLI tools (gsl-diagram, gsl-query, gsl-dialect, gsl-lsp)
	mkdir -p $(TMP_DIR)
	go build -o $(TMP_DIR)/gsl-diagram ./cmd/gsl-diagram
	go build -o $(TMP_DIR)/gsl-query ./cmd/gsl-query
	go build -o $(TMP_DIR)/gsl-dialect ./cmd/gsl-dialect
	go build -o $(TMP_DIR)/gsl-lsp ./cmd/gsl-lsp


