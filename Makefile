# Build configuration
BINARY_NAME := minui-map-txt-creator
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GIT_DIRTY := $(shell git diff --quiet 2>/dev/null || echo "+dirty")
VERSION := $(if $(VERSION),$(VERSION),$(GIT_COMMIT)$(GIT_DIRTY))
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"
BUILD_FLAGS := CGO_ENABLED=0

# Platform and architecture combinations
DARWIN_ARCHS := amd64 arm64
LINUX_ARCHS := amd64 arm64 arm
WINDOWS_ARCHS := amd64 arm64

# Default target
.PHONY: all
all: build

# Build all platforms and architectures
.PHONY: build
build: build-darwin build-linux build-windows

# Build Darwin (macOS) binaries
.PHONY: build-darwin
build-darwin:
	@echo "Building Darwin binaries..."
	@for arch in $(DARWIN_ARCHS); do \
		echo "  Building darwin/$$arch..."; \
		$(BUILD_FLAGS) GOOS=darwin GOARCH=$$arch go build $(LDFLAGS) -o build/$(BINARY_NAME)-darwin-$$arch .; \
	done

# Build Linux binaries
.PHONY: build-linux
build-linux:
	@echo "Building Linux binaries..."
	@for arch in $(LINUX_ARCHS); do \
		echo "  Building linux/$$arch..."; \
		$(BUILD_FLAGS) GOOS=linux GOARCH=$$arch go build $(LDFLAGS) -o build/$(BINARY_NAME)-linux-$$arch .; \
	done

# Build Windows binaries
.PHONY: build-windows
build-windows:
	@echo "Building Windows binaries..."
	@for arch in $(WINDOWS_ARCHS); do \
		echo "  Building windows/$$arch..."; \
		$(BUILD_FLAGS) GOOS=windows GOARCH=$$arch go build $(LDFLAGS) -o build/$(BINARY_NAME)-windows-$$arch.exe .; \
	done

# Build specific platform/architecture
# Usage: make build-specific PLATFORM=linux ARCH=amd64
.PHONY: build-specific
build-specific:
	@if [ -z "$(PLATFORM)" ] || [ -z "$(ARCH)" ]; then \
		echo "Usage: make build-specific PLATFORM=<platform> ARCH=<architecture>"; \
		echo "Available platforms: darwin, linux"; \
		echo "Available architectures: amd64, arm64, arm"; \
		exit 1; \
	fi
	@echo "Building $(PLATFORM)/$(ARCH)..."
	@mkdir -p build/
	@$(BUILD_FLAGS) GOOS=$(PLATFORM) GOARCH=$(ARCH) go build $(LDFLAGS) -o build/$(BINARY_NAME)-$(PLATFORM)-$(ARCH) .

# Create build directories
.PHONY: dirs
dirs:
	@mkdir -p build/

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf build/

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -cover ./...

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
.PHONY: lint
lint:
	@echo "Running linter..."
	@go vet ./...

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all           - Build all platforms and architectures (default)"
	@echo "  build         - Build all platforms and architectures"
	@echo "  build-darwin  - Build Darwin (macOS) binaries for amd64 and arm64"
	@echo "  build-linux   - Build Linux binaries for amd64, arm64, and arm"
	@echo "  build-windows - Build Windows binaries for amd64 and arm64"
	@echo "  build-specific - Build specific platform/architecture (use PLATFORM= and ARCH=)"
	@echo "  dirs          - Create build directories"
	@echo "  clean         - Remove build artifacts"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  help          - Show this help"
	@echo ""
	@echo "Examples:"
	@echo "  make build-specific PLATFORM=linux ARCH=amd64"
	@echo "  make build-specific PLATFORM=darwin ARCH=arm64"

# Ensure directories exist before building
build-darwin: dirs
build-linux: dirs
build-windows: dirs
build-specific: dirs
