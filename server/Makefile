export GOFLAGS := $(strip $(filter-out -trimpath,$(GOFLAGS)) -trimpath)

SQLC := go tool -modfile=tools/sqlc.mod sqlc
TEST := go tool -modfile=tools/gotestsum.mod gotestsum --format standard-quiet
LINT := go tool -modfile=tools/golangci-lint.mod golangci-lint
VULN := go tool -modfile=tools/govulncheck.mod govulncheck

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

MONTEREY_SYSTEM := 12.0
MONTEREY_GO := 1.26.12
MONTEREY_TAILSCALE := v1.102.5
MONTEREY := GOTOOLCHAIN=go$(MONTEREY_GO) go
MONTEREY_SYSTEMS ?= $(sort darwin $(shell go env GOHOSTOS))
MONTEREY_PROGRAMS := bin/monterey/tsyn-darwin-amd64 bin/monterey/tsyn-darwin-arm64
PACKAGES ?= ./...
NODE_PACKAGES := ./cmd/... ./internal/config ./internal/identity ./internal/installed ./internal/node/... ./internal/nodelink ./internal/release/...

.PHONY: build check contract cross current current-contract database generate hub lint lint-other-systems queries test tidy vuln
.PHONY: monterey monterey-build monterey-modules monterey-test monterey-tidy monterey-vet monterey-vuln

build cross lint-other-systems test monterey-tidy monterey-build monterey-test: | bin/CACHEDIR.TAG

bin/CACHEDIR.TAG:
	node ../scripts/mark-cache.mjs bin

build:
	go build -o bin/tsyn ./cmd/tsyn

check: tidy lint test cross current vuln monterey

cross:
	@for platform in $(PLATFORMS); do \
		for tags in '' nohub; do \
			name="$$platform$${tags:+ $$tags}"; \
			echo "build $$name"; \
			GOOS=$${platform%/*} GOARCH=$${platform#*/} CGO_ENABLED=0 go build -tags="$$tags" -ldflags='-s -w' -o bin/another-system ./cmd/tsyn || exit 1; \
			node ../scripts/check-program-size.mjs "$$name" bin/another-system || exit 1; \
		done; \
	done

current: generate
	git diff --exit-code -- . ../packages/api/openapi.json

current-contract: contract
	git diff --exit-code -- . ../packages/api/openapi.json

database:
	docker compose -f compose.dev.yml up -d --wait tests

generate: queries
	@$(MAKE) --no-print-directory contract

queries:
	$(SQLC) generate

contract:
	go run ./cmd/tsyn openapi > ../packages/api/openapi.json.new
	mv ../packages/api/openapi.json.new ../packages/api/openapi.json
	go run ./cmd/link-contract > internal/linkcontract/link.json.new
	mv internal/linkcontract/link.json.new internal/linkcontract/link.json

hub: export TSYN_ENV ?= development
hub: export TSYN_DATABASE_URL ?= postgres://tsynapse:tsynapse@127.0.0.1:54820/tsynapse
hub: export TSYN_FILES_DIR ?= $(CURDIR)/data/files
hub:
	go run ./cmd/tsyn hub

lint: here = $(if $(filter ./...,$(PACKAGES)),./...,$(shell go list -e -f '{{if or .GoFiles .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}' $(PACKAGES)))
lint:
	node ../scripts/check-shape.mjs
	$(if $(here),$(LINT) run --allow-parallel-runners $(here))
	@$(MAKE) --no-print-directory lint-other-systems monterey-vet

lint-other-systems: export GOBIN := $(CURDIR)/bin
lint-other-systems:
	@go install -modfile=tools/golangci-lint.mod tool
	@here=$$(go list -f '{{if .IgnoredGoFiles}}{{.ImportPath}}{{end}}' $(PACKAGES)) || exit 1; \
	for system in $(filter-out $(shell go env GOHOSTOS),linux darwin windows); do \
		export GOOS=$$system CGO_ENABLED=0; \
		there=$$(go list -e -f '{{if and .IgnoredGoFiles (or .GoFiles .TestGoFiles)}}{{.ImportPath}}{{end}}' $(PACKAGES)) || exit 1; \
		test -z "$$there" || { echo "vet for $$system"; go vet $$there; } || exit 1; \
		test -n "$$here" || continue; \
		folders=$$(go list -e -f '{{if or .GoFiles .TestGoFiles}}{{.Dir}}{{end}}' $$here) || exit 1; \
		echo "lint for $$system"; \
		test -z "$$folders" || bin/golangci-lint run --allow-parallel-runners $$folders || exit 1; \
	done

define test-and-repeat
@mkdir -p $(dir $(2)) && rm -f $(2)
$(1) --rerun-fails=1 --rerun-fails-max-failures=5 --rerun-fails-abort-on-data-race --rerun-fails-run-root-test \
	--rerun-fails-report=$(2) --packages="$(3)" -- $(4) -race -timeout 1200s
endef

test: here = $(shell go list -e -f '{{if or (not .IgnoredGoFiles) .GoFiles .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' $(PACKAGES))
test:
	$(call test-and-repeat,$(TEST),bin/failed-by-chance.txt,$(here))

tidy: monterey-tidy
	go mod tidy -diff

vuln:
	$(VULN) ./...

monterey: monterey-build monterey-vuln monterey-test

define derive-monterey-modules
mkdir -p $(1)
sed -e 's/^go .*/go $(MONTEREY_GO)/' -e 's/tailscale\.com v.*/tailscale.com $(MONTEREY_TAILSCALE)/' go.mod > $(1)/go.mod
cp go.sum $(1)/go.sum
$(MONTEREY) mod tidy -modfile=$(1)/go.mod
endef

monterey-modules:
	$(call derive-monterey-modules,monterey)

monterey-tidy:
	$(call derive-monterey-modules,bin/monterey)
	diff -u monterey/go.mod bin/monterey/go.mod
	diff -u monterey/go.sum bin/monterey/go.sum

monterey-build:
	@for program in $(MONTEREY_PROGRAMS); do \
		echo "build $$program"; \
		GOOS=darwin GOARCH=$${program##*-} CGO_ENABLED=0 $(MONTEREY) build -modfile=monterey/go.mod -o $$program ./cmd/tsyn || exit 1; \
	done
	go run ./cmd/macos-minimum $(MONTEREY_SYSTEM) $(MONTEREY_PROGRAMS)

monterey-vet:
	@for system in $(MONTEREY_SYSTEMS); do \
		export GOOS=$$system CGO_ENABLED=0; \
		here=$$($(MONTEREY) list -modfile=monterey/go.mod -e -f '{{if or .GoFiles .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' $(PACKAGES)) || exit 1; \
		test -n "$$here" || continue; \
		echo "vet for $$system with Go $(MONTEREY_GO), which builds tsyn for macOS 12"; \
		$(MONTEREY) vet -modfile=monterey/go.mod $$here || exit 1; \
	done

monterey-vuln: monterey-build
	@for program in $(MONTEREY_PROGRAMS); do $(VULN) -mode=binary $$program || exit 1; done

monterey-test:
	$(call test-and-repeat,GOTOOLCHAIN=go$(MONTEREY_GO) $(TEST),bin/monterey/failed-by-chance.txt,$(NODE_PACKAGES),-modfile=monterey/go.mod)
ifeq ($(shell uname -sm),Darwin arm64)
	$(call test-and-repeat,GOARCH=amd64 CGO_ENABLED=1 GOTOOLCHAIN=go$(MONTEREY_GO) $(TEST),bin/monterey/failed-by-chance-intel.txt,$(NODE_PACKAGES),-modfile=monterey/go.mod)
endif
