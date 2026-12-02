TEST_THRESHOLD_COVERAGE := 65.0
TAG ?= ~@gate_full
BDD_TIMEOUT ?= 120m
COVER_DIR := $(CURDIR)/.coverage
COVER_PKGS := ./internal/...,./pkg/...
BINARY_COVER_PKGS := ./cmd/...,$(COVER_PKGS)
REPORT_PKGS := github.com/brienze1/initializr/internal/...,github.com/brienze1/initializr/pkg/...
GOBIN_DIR := $(shell go env GOBIN)
ifeq ($(GOBIN_DIR),)
GOBIN_DIR := $(shell go env GOPATH)/bin
endif
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X github.com/brienze1/initializr/internal/infra/properties.version=$(VERSION) -X github.com/brienze1/initializr/internal/infra/properties.commit=$(COMMIT) -X github.com/brienze1/initializr/internal/infra/properties.date=$(DATE)

.PHONY: setup build validate sort-imports fix-struct-alignment vet check-dead-code dependency-check tests validate-coverage bdd bdd-fast gate-full unit sync-skills templates-gomod release-check release-snapshot

setup:
	go install golang.org/x/tools/cmd/goimports@v0.52.0
	go install github.com/dkorunic/betteralign/cmd/betteralign@v0.16.1
	go install golang.org/x/tools/cmd/deadcode@v0.52.0
	go install golang.org/x/vuln/cmd/govulncheck@v1.9.0
	go mod download

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o initializr ./cmd/initializr

validate:
	$(MAKE) sort-imports
	$(MAKE) fix-struct-alignment
	$(MAKE) vet
	$(MAKE) check-dead-code
	$(MAKE) dependency-check
	$(MAKE) tests
	$(MAKE) validate-coverage

sort-imports:
	$(GOBIN_DIR)/goimports -w -local github.com/brienze1/initializr ./cmd ./internal ./pkg ./test assets.go

fix-struct-alignment:
	@while true; do \
		$(GOBIN_DIR)/betteralign -apply ./...; \
		exit_code=$$?; \
		if [ $$exit_code -eq 0 ]; then break; \
		elif [ $$exit_code -ne 3 ]; then exit $$exit_code; fi; \
	done

vet:
	go vet ./...

check-dead-code:
	@output=$$($(GOBIN_DIR)/deadcode -test ./... 2>&1); \
	if [ -n "$$output" ]; then echo "$$output"; echo "Dead code found"; exit 1; fi; \
	echo "No dead code found."

dependency-check:
	$(GOBIN_DIR)/govulncheck ./...

tests:
	go run ./scripts/coverdir -reset $(COVER_DIR)
	go test ./test/unit/... -count=1 -cover -coverpkg=$(COVER_PKGS) -args -test.gocoverdir=$(COVER_DIR)
	GOCOVERDIR=$(COVER_DIR) INITIALIZR_COVER_PKGS=$(BINARY_COVER_PKGS) go test ./test/integration/steps/ -count=1 -timeout $(BDD_TIMEOUT) -scenarios="$(TAG)"
	go tool covdata textfmt -i=$(COVER_DIR) -pkg=$(REPORT_PKGS) -o coverage.out
	go tool cover -func coverage.out | tail -1

validate-coverage:
	@coverage=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%", "", $$NF); print $$NF}'); \
	if awk "BEGIN {exit !($$coverage < $(TEST_THRESHOLD_COVERAGE))}"; then \
		echo "Test coverage ($$coverage%) is below the required threshold ($(TEST_THRESHOLD_COVERAGE)%)."; exit 1; \
	fi; \
	echo "Test coverage meets the required threshold ($$coverage% >= $(TEST_THRESHOLD_COVERAGE)%)."

bdd:
	go test ./test/integration/steps/ -count=1 -timeout $(BDD_TIMEOUT) -scenarios="$(TAG)"

bdd-fast:
	$(MAKE) bdd TAG="~@gate && ~@gate_full"

gate-full:
	$(MAKE) bdd TAG="@gate_full"

unit:
	go test ./test/unit/... -count=1

sync-skills:
	./scripts/sync-skills.sh

templates-gomod:
	./scripts/templates-gomod.sh

release-check:
	goreleaser check

release-snapshot:
	goreleaser release --snapshot --clean --skip=publish
