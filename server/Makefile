SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
VULN := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

PLATFORMS := linux/amd64 linux/arm64 darwin/arm64 windows/amd64

.PHONY: build check cross current generate hub lint test tidy vuln

build:
	go build -trimpath -o bin/tsyn ./cmd/tsyn

check: tidy lint test cross current vuln

cross:
	@for platform in $(PLATFORMS); do \
		echo "build $$platform"; \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} CGO_ENABLED=0 go build -o /dev/null ./cmd/tsyn || exit 1; \
	done

current: generate
	git diff --exit-code -- . ../packages/api/openapi.json

generate:
	$(SQLC) generate
	go run ./cmd/tsyn openapi > ../packages/api/openapi.json

hub: export TSYN_ENV ?= development
hub: export TSYN_DATABASE_URL ?= postgres://tsynapse:tsynapse@127.0.0.1:54820/tsynapse
hub: export TSYN_FILES_DIR ?= $(CURDIR)/bin/files
hub:
	go run ./cmd/tsyn hub

lint:
	$(LINT) run ./...

test:
	go test -race -timeout 120s ./...

tidy:
	go mod tidy -diff

vuln:
	$(VULN) ./...
