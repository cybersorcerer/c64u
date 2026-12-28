# c64u Makefile
# Build automation for the C64 Ultimate CLI tool

# Version information
# RELEASE is the version this tree builds — bump it when starting a release,
# together with the version named in skills/c64u-cli/SKILL.md.
# It no longer comes from `git describe`, which reported the last tag plus a
# commit count (v0.8.1-42-g38f783c) rather than the version being worked on.
# The commit is reported separately, so a build stays identifiable either way.
RELEASE := v1.3.0
DIRTY := $(shell git diff --quiet HEAD 2>/dev/null || echo "-dirty")
VERSION := $(RELEASE)$(DIRTY)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Build variables
BINARY_NAME := c64u
# The video window is a program of its own: Ebitengine's init registers every
# process with the macOS WindowServer, and c64u is started far too often for
# that (see internal/videoexec).
VIDEO_NAME := c64u-video
BUILD_DIR := build
DIST_DIR := dist
GO_FILES := $(shell find . -name '*.go' -type f)
# Embedded into the binary for "c64u skill" (../../skills/embed.go).
SKILL_FILES := $(wildcard ../../skills/*.go ../../skills/*/SKILL.md ../../skills/*/references/* ../../skills/*/examples/*)

# Go build flags
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

# Ebitengine's Metal backend still calls CVDisplayLink, which macOS 15 marked
# deprecated. The warnings come from that dependency, not from this code, and
# cannot be fixed here - so they are silenced instead of burying every build in
# them. Remove this once Ebitengine moves to NSView.displayLink.
CGO_CFLAGS ?= -Wno-deprecated-declarations
export CGO_CFLAGS

# Default target
.PHONY: all
all: build

# Build the binary for current platform
.PHONY: build
build: $(BUILD_DIR)/$(BINARY_NAME) $(BUILD_DIR)/$(VIDEO_NAME)

# The version and commit in the binary change without any source file changing: a
# commit makes "-dirty" go away. The stamp is only rewritten when they differ, so
# the binary is rebuilt then and only then.
VERSION_STAMP := $(BUILD_DIR)/.version

.PHONY: FORCE
$(VERSION_STAMP): FORCE
	@mkdir -p $(BUILD_DIR)
	@echo "$(VERSION) $(COMMIT)" | cmp -s - $@ || echo "$(VERSION) $(COMMIT)" > $@

$(BUILD_DIR)/$(BINARY_NAME): $(GO_FILES) $(SKILL_FILES) $(VERSION_STAMP) Makefile
	@echo "Building $(BINARY_NAME) $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	@test -d ./cmd/c64u || (echo "Error: ./cmd/c64u directory not found" && exit 1)
	go build -a $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/c64u

$(BUILD_DIR)/$(VIDEO_NAME): $(GO_FILES) Makefile
	@echo "Building $(VIDEO_NAME) $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	go build -a -o $(BUILD_DIR)/$(VIDEO_NAME) ./cmd/c64u-video

# Install to ~/.local/bin
.PHONY: install
# The existing binary is removed rather than overwritten. Copying onto it leaves
# macOS killing the result with SIGKILL on every start, even though the bytes
# are identical to the one in build/ and codesign calls the signature valid;
# clearing the extended attributes does not help, a fresh file does.
install: build
	@echo "Installing $(BINARY_NAME)..."
	@mkdir -p $$HOME/.local/bin
	@rm -f $$HOME/.local/bin/$(BINARY_NAME) $$HOME/.local/bin/$(VIDEO_NAME)
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(BUILD_DIR)/$(VIDEO_NAME) $$HOME/.local/bin/
	@echo "Installed to $$HOME/.local/bin/$(BINARY_NAME) and $(VIDEO_NAME)"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR) $(DIST_DIR)
	rm -f coverage.out coverage.html

# Build for all platforms using GoReleaser
.PHONY: release
release:
	@echo "Building release with GoReleaser..."
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --snapshot --clean; \
	else \
		echo "GoReleaser not found. Installing..."; \
		echo "Run: brew install goreleaser (macOS) or go install github.com/goreleaser/goreleaser@latest"; \
		echo ""; \
		echo "Falling back to manual build..."; \
		$(MAKE) release-manual; \
	fi

# Manual build for all platforms (fallback)
.PHONY: release-manual
release-manual: clean
	@echo "Building release binaries manually..."
	@mkdir -p $(DIST_DIR)

	@echo "Building for macOS (Intel)..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/c64u
	GOOS=darwin GOARCH=amd64 go build -o $(DIST_DIR)/$(VIDEO_NAME)-darwin-amd64 ./cmd/c64u-video

	@echo "Building for macOS (Apple Silicon)..."
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/c64u
	GOOS=darwin GOARCH=arm64 go build -o $(DIST_DIR)/$(VIDEO_NAME)-darwin-arm64 ./cmd/c64u-video

	@echo "Building for Linux (amd64)..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/c64u
	GOOS=linux GOARCH=amd64 go build -o $(DIST_DIR)/$(VIDEO_NAME)-linux-amd64 ./cmd/c64u-video

	@echo "Building for Linux (arm64)..."
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/c64u
	GOOS=linux GOARCH=arm64 go build -o $(DIST_DIR)/$(VIDEO_NAME)-linux-arm64 ./cmd/c64u-video

	@echo "Building for Windows (amd64)..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/c64u
	GOOS=windows GOARCH=amd64 go build -o $(DIST_DIR)/$(VIDEO_NAME)-windows-amd64.exe ./cmd/c64u-video

	@echo "Release binaries built in $(DIST_DIR)/"
	@ls -lh $(DIST_DIR)/

# Create a GitHub release using GoReleaser
.PHONY: release-publish
release-publish:
	@echo "Publishing release with GoReleaser..."
	@if [ -z "$(GITHUB_TOKEN)" ]; then \
		echo "Error: GITHUB_TOKEN environment variable not set"; \
		echo "Set it with: export GITHUB_TOKEN=your_github_token"; \
		exit 1; \
	fi
	goreleaser release --clean

# Attach wedge.crt and the skill archives to the GitHub release of $(RELEASE).
# CI cannot build them: both need Kick Assembler, and theweb.dk answers scripts
# with a "One moment, please..." page instead of the zip. Run this once the tag's
# Release workflow has created the release. The checksums of these files replace
# any earlier ones in checksums.txt, so running it twice is harmless.
ASSETS_DIR := $(BUILD_DIR)/release-assets

.PHONY: release-assets
release-assets:
	@gh release view $(RELEASE) >/dev/null 2>&1 || { \
		echo "No GitHub release $(RELEASE) yet - push the tag and wait for the Release workflow"; \
		exit 1; }
	$(MAKE) -C ../../c64/wedge clean all
	$(MAKE) -C ../../skills clean dist
	@rm -rf $(ASSETS_DIR)
	@mkdir -p $(ASSETS_DIR)
	@cp ../../c64/wedge/build/wedge.crt ../../skills/dist/*.tar.gz ../../skills/dist/*.zip $(ASSETS_DIR)/
	@cd $(ASSETS_DIR) && ls > ../release-assets.names && \
		gh release download $(RELEASE) --pattern checksums.txt --dir . && \
		awk 'NR==FNR { skip[$$0]; next } !($$2 in skip)' ../release-assets.names checksums.txt > checksums.new && \
		shasum -a 256 $$(cat ../release-assets.names) >> checksums.new && \
		mv checksums.new checksums.txt && rm ../release-assets.names
	gh release upload $(RELEASE) --clobber $(ASSETS_DIR)/*

# Download dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter. The version is pinned and built by the local Go toolchain: a
# golangci-lint built with an older Go crashes on newer sources, and CI and
# every checkout have to agree on the findings.
GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: lint
lint:
	@echo "Running linter..."
	go run $(GOLANGCI_LINT) run ./...

# Run the binary (for testing)
.PHONY: run
run: build
	$(BUILD_DIR)/$(BINARY_NAME)

# Development build with verbose output
.PHONY: dev
dev:
	@echo "Building development version..."
	@mkdir -p $(BUILD_DIR)
	go build -v -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/c64u

# Show help
.PHONY: help
help:
	@echo "c64u Makefile targets:"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build           - Build c64u and c64u-video for current platform"
	@echo "  make install         - Install both to ~/.local/bin"
	@echo "  make dev             - Build development version with verbose output"
	@echo ""
	@echo "Release Commands:"
	@echo "  make release         - Build for all platforms (uses GoReleaser if available)"
	@echo "  make release-manual  - Build for all platforms manually"
	@echo "  make release-publish - Publish release to GitHub (requires GITHUB_TOKEN)"
	@echo "  make release-assets  - Attach wedge.crt and the skill archives to the release"
	@echo ""
	@echo "Testing Commands:"
	@echo "  make test            - Run tests"
	@echo "  make test-coverage   - Run tests with coverage report"
	@echo ""
	@echo "Development Commands:"
	@echo "  make deps            - Download and tidy dependencies"
	@echo "  make fmt             - Format code"
	@echo "  make lint            - Run linter"
	@echo "  make clean           - Remove build artifacts"
	@echo "  make run             - Build and run the binary"
	@echo ""
	@echo "  make help            - Show this help message"
	@echo ""
	@echo "Version: $(VERSION)"
	@echo "Commit:  $(COMMIT)"
	@echo "Date:    $(DATE)"
	@echo ""
	@echo "GoReleaser: $$(command -v goreleaser >/dev/null 2>&1 && echo 'installed' || echo 'not installed')"
