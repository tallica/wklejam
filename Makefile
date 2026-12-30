.PHONY: check check-web check-app frontend bindings run dev dev-binary build install test test-go test-web race vet lint lint-go lint-web fmt fmt-check audit notices notices-check release-notes package icons clean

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
PRETTIER := npx --yes prettier@3.10.3
WAILS    := go tool wails3
APP_NAME := Wklejam
APP      := bin/$(APP_NAME).app
ZIP      := $(BINARY)_$(BUNDLE_VERSION)_macos.zip
# The Wails runtime links AppKit and WebKit through cgo. Go 1.27 itself
# targets macOS 13, so the C objects do too; Info.plist says the same.
MACOS    := 13.0
DARWIN   := CGO_ENABLED=1 GOOS=darwin MACOSX_DEPLOYMENT_TARGET=$(MACOS) \
            CGO_CFLAGS=-mmacosx-version-min=$(MACOS) CGO_LDFLAGS=-mmacosx-version-min=$(MACOS)
# private_mac_apis lets Wails clear the webview's white background, which
# otherwise shows outside the panel's rounded corners.
GOBUILD  := $(DARWIN) go build -tags production,private_mac_apis -trimpath -ldflags "-s -w $(LDFLAGS)"

# The gate before every commit. CI runs check-web and check-app instead.
check: vet lint test build

# CI's Linux job. Without cgo, generating the bindings needs no GTK there;
# purego selects the Wails backend that type-checks that way.
check-web: export CGO_ENABLED := 0
check-web: export GOFLAGS := -tags=purego
check-web: frontend lint-web test-web

# CI's macOS job: everything that loads the AppKit and WebKit packages.
check-app: vet lint-go race build notices-check audit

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
	$(DARWIN) go build -tags private_mac_apis -ldflags "$(LDFLAGS)" -o bin/$(BINARY)-dev ./cmd/$(BINARY)

# $(call bundle,<binary>,<app>): wraps a built binary in an ad-hoc signed app,
# with the licence and notices that must travel with it.
define bundle
rm -rf $(2)
mkdir -p $(2)/Contents/MacOS $(2)/Contents/Resources
cp $(1) $(2)/Contents/MacOS/$(BINARY)
cp build/darwin/Info.plist $(2)/Contents/
plutil -replace CFBundleShortVersionString -string $(BUNDLE_VERSION) $(2)/Contents/Info.plist
plutil -replace CFBundleVersion -string $(BUNDLE_VERSION) $(2)/Contents/Info.plist
cp LICENSE THIRD_PARTY_NOTICES.md build/darwin/icon.icns $(2)/Contents/Resources/
codesign --force --sign - $(2)
endef

build: frontend
	$(GOBUILD) -o bin/$(BINARY) ./cmd/$(BINARY)
	$(call bundle,bin/$(BINARY),$(APP))

install: build
	mkdir -p $(HOME)/Applications
	rm -rf $(HOME)/Applications/$(APP_NAME).app
	cp -R $(APP) $(HOME)/Applications/

test: test-go test-web

test-go: frontend
	go test ./...

test-web: frontend
	cd frontend && npm test

# For changes that touch goroutines, timers or shared state.
race: frontend
	go test -race ./...

vet: frontend
	go vet ./...

lint: lint-go lint-web

lint-go: frontend
	golangci-lint run

lint-web: frontend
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
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

# THIRD_PARTY_NOTICES.md from the modules the release binaries link and the
# npm packages they embed, after a licence check; CI runs notices-check, which
# fails when the file is stale.
notices: frontend
	@scripts/notices.sh --cgo

notices-check: frontend
	@scripts/notices.sh --check --cgo

release-notes:
	@test -n "$(TAG)" || { echo "usage: make release-notes TAG=vX.Y.Z" >&2; exit 2; }
	@scripts/release-notes.sh "$(TAG)"

# The release download: a universal (arm64 + amd64) app, zipped into dist/ with
# its checksum. CI publishes these on a v* tag.
package: frontend
	rm -rf dist
	mkdir -p dist
	GOARCH=arm64 $(GOBUILD) -o dist/$(BINARY)-arm64 ./cmd/$(BINARY)
	GOARCH=amd64 $(GOBUILD) -o dist/$(BINARY)-amd64 ./cmd/$(BINARY)
	lipo -create -output dist/$(BINARY) dist/$(BINARY)-arm64 dist/$(BINARY)-amd64
	$(call bundle,dist/$(BINARY),dist/$(APP_NAME).app)
	ditto -c -k --keepParent dist/$(APP_NAME).app dist/$(ZIP)
	cd dist && shasum -a 256 $(ZIP) > checksums.txt

# Only needed after editing an SVG in build/icons/.
icons:
	@scripts/icons.sh

clean:
	rm -rf bin dist frontend/dist frontend/bindings
