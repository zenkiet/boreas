.PHONY: all build frontend run dev clean fmt hooks test test-race test-integration test-docker lint db openapi openapi-check

VERSION ?= $(shell git describe --tags --always --dirty)
GO_VERSION := $(shell awk '/^go /{print $$2}' go.mod)
LINT := GOTOOLCHAIN=go$(GO_VERSION) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

all: build

frontend:
	pnpm -C frontend install --frozen-lockfile
	pnpm -C frontend build
	@touch internal/web/public/.gitkeep

build: frontend
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o boreas ./cmd/boreas
	@echo "Boreas $(VERSION) built successfully"

run: build
	./boreas

dev:
	go run ./cmd/boreas

db:
	docker compose up -d boreas-db

clean:
	rm -f boreas

fmt:
	$(LINT) fmt $(ARGS)

hooks:
	lefthook install

openapi:
	go run ./cmd/openapi > api/openapi.yaml
	@echo "api/openapi.yaml updated"

openapi-check:
	@go run ./cmd/openapi | diff -u api/openapi.yaml - \
		|| (echo "api/openapi.yaml is stale; run 'make openapi'" && exit 1)

test:
	go test ./...

test-docker:
	BOREAS_TEST_DOCKER=1 go test ./internal/infra/docker/... -count=1

test-integration:
	BOREAS_TEST_DATABASE_URL=$${BOREAS_TEST_DATABASE_URL:-postgres://postgres:postgres@localhost:5432/boreas?sslmode=disable} \
		go test ./internal/infra/postgres/... -count=1

test-race:
	CGO_ENABLED=1 go test -race ./...

lint:
	$(LINT) run ./...
