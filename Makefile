# PgMCP build and verification.
#
# Implements: J-01@1/FR-16, J-01@1/FR-19, J-01@1/CON-01, J-02@1/NFR-03
# Follows: ADR-01@1, ADR-05@1

# The repository must not depend on a surrounding go.work (ADR-01@1).
export GOWORK := off

VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
APP_PKG   := tideland.dev/go/pgmcp/internal/application
LDFLAGS   := -X $(APP_PKG).version=$(VERSION)
MODULES   := . development/tools/traceability
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64

.PHONY: build test race integration fmt-check vet traceability check dist dist-all clean

# Build the executable for the host without version injection.
build:
	go build ./...

test:
	@for m in $(MODULES); do (cd $$m && go test ./...) || exit 1; done

race:
	@for m in $(MODULES); do (cd $$m && go test -race ./...) || exit 1; done

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	@for m in $(MODULES); do (cd $$m && go vet ./...) || exit 1; done

# Run tests against a developer-supplied PostgreSQL (PGMCP_TEST_DSN, a
# postgres:// URL). Not part of check; tests skip when it is unset.
integration:
	go test -tags integration -count=1 ./internal/... ./cmd/...

# Verify documentation, traceability, coverage, structure and links.
traceability:
	cd development/tools/traceability && go run . -root ../../.. -report

check: fmt-check vet race traceability

# Build the host executable to dist/pgmcp.
dist:
	@mkdir -p dist
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/pgmcp ./cmd/pgmcp

# Build release archives and checksums for all supported platforms.
dist-all:
	@rm -rf dist && mkdir -p dist
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		name=pgmcp-$(VERSION)-$$os-$$arch; exe=pgmcp; \
		[ "$$os" = windows ] && exe=pgmcp.exe; \
		mkdir -p dist/$$name; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$$name/$$exe ./cmd/pgmcp || exit 1; \
		cp LICENSE README.md dist/$$name/; \
		if [ "$$os" = windows ]; then (cd dist && zip -qr $$name.zip $$name); \
		else tar -C dist -czf dist/$$name.tar.gz $$name; fi; \
		rm -rf dist/$$name; \
	done
	cd dist && shasum -a 256 pgmcp-* > SHA256SUMS

clean:
	rm -rf dist
