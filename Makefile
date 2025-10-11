# Build configuration
BINARY_NAME := map-txt-generator
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"
BUILD_FLAGS := CGO_ENABLED=0

# Platform and architecture combinations
DARWIN_ARCHS := amd64 arm64
LINUX_ARCHS := amd64 arm64 arm

# Default target
.PHONY: all
all: build

# Build all platforms and architectures
.PHONY: build
build: build-darwin build-linux

# Build Darwin (macOS) binaries
.PHONY: build-darwin
build-darwin:
	@echo "Building Darwin binaries..."
	@for arch in $(DARWIN_ARCHS); do \
		echo "  Building darwin/$$arch..."; \
		$(BUILD_FLAGS) GOOS=darwin GOARCH=$$arch go build $(LDFLAGS) -o builds/darwin/$(BINARY_NAME)-$$arch .; \
	done

# Build Linux binaries
.PHONY: build-linux
build-linux:
	@echo "Building Linux binaries..."
	@for arch in $(LINUX_ARCHS); do \
		echo "  Building linux/$$arch..."; \
		$(BUILD_FLAGS) GOOS=linux GOARCH=$$arch go build $(LDFLAGS) -o builds/linux/$(BINARY_NAME)-$$arch .; \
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
	@mkdir -p builds/$(PLATFORM)
	@$(BUILD_FLAGS) GOOS=$(PLATFORM) GOARCH=$(ARCH) go build $(LDFLAGS) -o builds/$(PLATFORM)/$(BINARY_NAME)-$(ARCH) .

# Create build directories
.PHONY: dirs
dirs:
	@mkdir -p builds/darwin builds/linux

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf builds/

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
build-specific: dirs
