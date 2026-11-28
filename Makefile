.PHONY: check frontend bindings run dev dev-binary build install test race vet lint fmt fmt-check audit notices notices-check release-notes release-check release-snapshot clean

BINARY   := wklejam
PKG      := github.com/tallica/wklejam
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT   := $(shell git rev-parse --verify -q HEAD)
DATE     := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -X $(PKG)/internal/version.Version=$(VERSION) \
            -X $(PKG)/internal/version.Commit=$(COMMIT) \
            -X $(PKG)/internal/version.Date=$(DATE)
# Info.plist wants x.y.z: a commit tagged vX.Y.Z gets X.Y.Z, any other 0.0.0.
BUNDLE_VERSION := $(or $(shell git describe --tags --exact-match --match 'v[0-9]*' 2>/dev/null \
                    | sed -n 's/^v\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\).*/\1/p'),0.0.0)
PRETTIER := npx --yes prettier@3.10.1
WAILS    := go tool wails3
APP      := bin/$(BINARY).app
# The Wails runtime links AppKit and WebKit through cgo. Go 1.27 itself
# targets macOS 13, so the C objects do too; Info.plist says the same.
MACOS    := 13.0
DARWIN   := CGO_ENABLED=1 GOOS=darwin MACOSX_DEPLOYMENT_TARGET=$(MACOS) \
            CGO_CFLAGS=-mmacosx-version-min=$(MACOS) CGO_LDFLAGS=-mmacosx-version-min=$(MACOS)

# The gate before every commit; CI also runs race tests and audit.
check: vet lint test build

# //go:embed needs frontend/dist, so every target that compiles Go needs this.
frontend: bindings
	cd frontend && npm ci --no-audit --no-fund && npm run build

bindings:
	$(WAILS) generate bindings -clean=true -ts ./cmd/$(BINARY)

run: build
	$(APP)/Contents/MacOS/$(BINARY)

# Rebuilds on Go changes, with Vite serving the frontend (build/config.yml).
dev: frontend
	$(WAILS) dev -config build/config.yml

# The binary build/config.yml runs under `make dev`: no production tag, so it
# loads the frontend from the Vite dev server.
dev-binary: bindings
	$(DARWIN) go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY)-dev ./cmd/$(BINARY)

build: frontend
	rm -rf $(APP)
	mkdir -p $(APP)/Contents/MacOS
	$(DARWIN) go build -tags production -trimpath -ldflags "-s -w $(LDFLAGS)" \
		-o $(APP)/Contents/MacOS/$(BINARY) ./cmd/$(BINARY)
	cp build/darwin/Info.plist $(APP)/Contents/
	plutil -replace CFBundleShortVersionString -string $(BUNDLE_VERSION) $(APP)/Contents/Info.plist
	plutil -replace CFBundleVersion -string $(BUNDLE_VERSION) $(APP)/Contents/Info.plist
	codesign --force --sign - $(APP)

install: build
	mkdir -p $(HOME)/Applications
	rm -rf $(HOME)/Applications/$(BINARY).app
	cp -R $(APP) $(HOME)/Applications/

test: frontend
	go test ./...

# For changes that touch goroutines, timers or shared state.
race: frontend
	go test -race ./...

vet: frontend
	go vet ./...

lint: frontend
	golangci-lint run
	cd frontend && npm run check

# Go through the formatters .golangci.yml enables, so `make lint` agrees;
# Prettier for Markdown, YAML, JSON and JS. CI runs fmt-check.
fmt:
	golangci-lint fmt
	$(PRETTIER) --write --log-level warn .

fmt-check:
	$(PRETTIER) --check --log-level warn .

# Vulnerabilities the code can reach, from the Go vulnerability database.
audit: frontend
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

# THIRD_PARTY_NOTICES.md from the modules the release binaries link and the
# npm packages they embed, after a licence check; CI runs notices-check, which
# fails when the file is stale.
notices: frontend
	@scripts/notices.sh

notices-check: frontend
	@scripts/notices.sh --check

release-notes:
	@test -n "$(TAG)" || { echo "usage: make release-notes TAG=vX.Y.Z" >&2; exit 2; }
	@scripts/release-notes.sh "$(TAG)"

release-check:
	goreleaser check

release-snapshot:
	goreleaser release --snapshot --clean

clean:
	rm -rf bin dist .archive frontend/dist frontend/bindings
