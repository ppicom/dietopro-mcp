LINT_VERSION := v2.16.0
LINTER := .tools/$(LINT_VERSION)/golangci-lint
MISE ?= mise exec --
RUN := $(MISE) env GOTOOLCHAIN=local GOPROXY=off
GO := $(RUN) go

.PHONY: build setup dependencies check lint test test-race record test-local fixtures

build:
	$(GO) build -o bin/dietopro-mcp ./cmd/dietopro-mcp

setup:
	mise install
	$(MAKE) dependencies
	git config --local core.hooksPath .githooks

dependencies:
	$(MISE) go mod download
	GOBIN="$(CURDIR)/$(dir $(LINTER))" $(MISE) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION)

check: lint build test test-race

lint:
	@files="$$($(RUN) gofmt -l $(wildcard cmd internal))" || exit 1; \
	if test -n "$$files"; then printf 'Run gofmt on these files\n%s\n' "$$files"; exit 1; fi
	$(GO) vet ./...
	$(RUN) $(LINTER) run ./...

test:
	python3 -m unittest discover -s release
	$(GO) test -cover ./...

test-race:
	$(GO) test -race ./...

record:
	$(GO) test -count=1 -run '^TestPrivatePlan$$' ./internal/testutil -args -record

test-local:
	$(GO) test -count=1 -run '^TestPrivatePlan$$' ./internal/testutil -args -replay

fixtures:
	$(GO) test -count=1 -run '^TestPrivatePlan$$' ./internal/testutil -args -fixtures

.PHONY: update-golden
update-golden:
	$(GO) test -count=1 -run '^TestPublicFixture$$' ./internal/testutil
	$(GO) test -count=1 -run '^TestGolden$$' ./internal/server -args -update-golden

.PHONY: test-live
test-live: build
	$(GO) test -count=1 -v -run '^TestLive$$' ./internal/server -args -live

.PHONY: release-tools
release-tools: scanner
	python3 release/install.py
	GOBIN="$(CURDIR)/.tools/release" $(MISE) go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

.PHONY: release-preview
release-preview:
	$(MISE) python3 release/preview.py

.PHONY: scan scanner
scanner:
	GOBIN="$(CURDIR)/.tools/release" $(MISE) go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

scan: scanner
	$(MISE) env PYTHONPATH=release python3 -c 'from preview import scan; scan()'
