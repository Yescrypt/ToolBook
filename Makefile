# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

.PHONY: ci-local dev web build toolbook test lint validate release-snapshot clean

GO ?= go
PNPM ?= pnpm

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%d)
LDFLAGS := -s -w \
	-X github.com/Yescrypt/ToolBook/internal/version.Version=$(VERSION) \
	-X github.com/Yescrypt/ToolBook/internal/version.Commit=$(COMMIT) \
	-X github.com/Yescrypt/ToolBook/internal/version.Date=$(DATE)

dev:
	$(GO) run ./cmd/toolbook serve --data-dir-repo . &
	cd web && $(PNPM) dev

web:
	cd web && $(PNPM) build
	cp web/node_modules/simple-icons/icons/*.svg internal/icons/simpleicons/
	cd web && node scripts/csp-hashes.mjs && node scripts/components.mjs
	mkdir -p internal/app/webout
	find internal/app/webout -mindepth 1 -not -name README.txt -delete
	cp -r web/out/. internal/app/webout/

coredata:
	find internal/coredata/files -mindepth 1 -not -name README.txt -delete
	mkdir -p internal/coredata/files/tools internal/coredata/files/workflows internal/coredata/files/icons
	cp data/tools/*.json internal/coredata/files/tools/
	-cp data/workflows/*.json internal/coredata/files/workflows/
	-cp data/icons/* internal/coredata/files/icons/
	cp data/catalogue-changes.json internal/coredata/files/

build: web coredata
	$(MAKE) toolbook VERSION="$(VERSION)" COMMIT="$(COMMIT)" DATE="$(DATE)"

toolbook:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o toolbook ./cmd/toolbook

test:
	$(GO) test -race ./...
	cd web && $(PNPM) test

ci-local:
	bash scripts/ci-local.sh

lint:
	gofmt -l cmd internal
	$(GO) vet ./...
	golangci-lint run ./...
	cd web && $(PNPM) lint
	cd web && $(PNPM) typecheck

validate:
	$(GO) run ./cmd/toolbook validate data/

release-snapshot:
	goreleaser release --snapshot --clean

clean:
	rm -rf toolbook internal/app/webout web/out web/.next dist
