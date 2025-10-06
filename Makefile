# Makefile for Kubernetes API Server Performance Checker

# Build variables
BINARY_NAME=kastency
VERSION?=$(shell git describe --tags --always --dirty)
COMMIT?=$(shell git rev-parse HEAD)
DATE?=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
BUILD_DIR=./bin
SOURCE_DIR=./cmd

# Go variables
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)
GO_BUILD_FLAGS=-ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" -trimpath

# Default target
.PHONY: all
all: clean build

# Build the binary
.PHONY: build
build:
	@echo "Building ${BINARY_NAME} for ${GOOS}/${GOARCH}..."
	@mkdir -p ${BUILD_DIR}
	CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} go build ${GO_BUILD_FLAGS} -o ${BUILD_DIR}/${BINARY_NAME} ${SOURCE_DIR}/main.go

# Build for multiple platforms
.PHONY: build-all
build-all: clean
	@echo "Building for multiple platforms..."
	@mkdir -p ${BUILD_DIR}
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ${GO_BUILD_FLAGS} -o ${BUILD_DIR}/${BINARY_NAME}-linux-amd64 ${SOURCE_DIR}/main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ${GO_BUILD_FLAGS} -o ${BUILD_DIR}/${BINARY_NAME}-darwin-amd64 ${SOURCE_DIR}/main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ${GO_BUILD_FLAGS} -o ${BUILD_DIR}/${BINARY_NAME}-darwin-arm64 ${SOURCE_DIR}/main.go
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ${GO_BUILD_FLAGS} -o ${BUILD_DIR}/${BINARY_NAME}-windows-amd64.exe ${SOURCE_DIR}/main.go

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...

# Run with race detection
.PHONY: test-race
test-race:
	@echo "Running tests with race detection..."
	go test -race -v ./...

# Lint code
.PHONY: lint
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf ${BUILD_DIR}
	rm -rf ./results
	rm -rf ./dist

# Install the binary
.PHONY: install
install: build
	@echo "Installing ${BINARY_NAME}..."
	cp ${BUILD_DIR}/${BINARY_NAME} /usr/local/bin/

# Generate sample config
.PHONY: sample-config
sample-config:
	@echo "Generating sample configuration..."
	@mkdir -p configs
	@echo '{\n  "duration": 60,\n  "concurrency": 10,\n  "rate": 50,\n  "resource_type": "pods",\n  "namespace": "default",\n  "verbose": true,\n  "load_test": {\n    "operations": [\n      {"verb": "GET", "resource": "pods", "weight": 0.5},\n      {"verb": "LIST", "resource": "pods", "weight": 0.3},\n      {"verb": "POST", "resource": "configmaps", "weight": 0.2}\n    ],\n    "warmup": 10,\n    "cooldown": 5\n  },\n  "metrics": {\n    "collection_interval": "5s",\n    "enable_etcd_metrics": true,\n    "prometheus_url": ""\n  },\n  "results": {\n    "output_dir": "./results",\n    "formats": ["json", "csv", "html"],\n    "realtime_display": true\n  }\n}' > configs/sample.json
	@echo "Sample configuration created at configs/sample.json"

# Run a quick test
.PHONY: quick-test
quick-test: build
	@echo "Running quick test (30 seconds, 5 concurrent users, 10 RPS)..."
	./${BUILD_DIR}/${BINARY_NAME} --duration 30 --concurrency 5 --rate 10 --verbose

# Run example test with config file
.PHONY: test-with-config
test-with-config: build sample-config
	@echo "Running test with configuration file..."
	./${BUILD_DIR}/${BINARY_NAME} --config configs/sample.json

# Development setup
.PHONY: dev-setup
dev-setup: deps
	@echo "Setting up development environment..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)

# GoReleaser targets

# Release dry-run (test without publishing)
.PHONY: release-dry-run
release-dry-run:
	@echo "Running release dry-run..."
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --snapshot --clean --skip=publish; \
		echo "✅ Dry-run complete, check dist/ directory"; \
	else \
		echo "❌ goreleaser not found. Install with:"; \
		echo "  go install github.com/goreleaser/goreleaser@latest"; \
		exit 1; \
	fi

# Create snapshot release
.PHONY: snapshot
snapshot:
	@echo "Creating snapshot release..."
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --snapshot --clean; \
		echo "✅ Snapshot created in dist/ directory"; \
	else \
		echo "❌ goreleaser not found. Install with:"; \
		echo "  go install github.com/goreleaser/goreleaser@latest"; \
		exit 1; \
	fi

# Create and publish release (requires git tag)
.PHONY: release
release:
	@echo "Creating release..."
	@if [ -z "$(shell git describe --exact-match --tags HEAD 2>/dev/null)" ]; then \
		echo "❌ No git tag found. Create a tag first with:"; \
		echo "  git tag v1.0.0"; \
		echo "  git push origin v1.0.0"; \
		exit 1; \
	fi
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --clean; \
		echo "✅ Release complete"; \
	else \
		echo "❌ goreleaser not found. Install with:"; \
		echo "  go install github.com/goreleaser/goreleaser@latest"; \
		exit 1; \
	fi

# Production demo targets

# Low-impact demo
.PHONY: demo-low
demo-low: build
	@echo "Running low-impact demo test..."
	./${BUILD_DIR}/${BINARY_NAME} -c configs/production-low.json
	@echo "✅ Demo complete, check results/ directory"

# Medium-impact demo
.PHONY: demo-medium
demo-medium: build
	@echo "⚠️  Running medium-impact demo test..."
	./${BUILD_DIR}/${BINARY_NAME} -c configs/production-medium.json
	@echo "✅ Demo complete, check results/ directory"

# High-impact demo (with confirmation)
.PHONY: demo-high
demo-high: build
	@echo "🚨 WARNING: Running HIGH IMPACT test - use only in test environments!"
	@echo "This will generate significant load on your Kubernetes cluster."
	@read -p "Are you sure you want to continue? [y/N] " confirm && [ "$$confirm" = "y" ]
	./${BUILD_DIR}/${BINARY_NAME} -c configs/production-high.json
	@echo "✅ High-impact demo complete, check results/ directory"

# Version info
.PHONY: version
version:
	@echo "Version Information:"
	@echo "  Version: ${VERSION}"
	@echo "  Commit:  ${COMMIT}"
	@echo "  Date:    ${DATE}"

# Setup goreleaser
.PHONY: setup-goreleaser
setup-goreleaser:
	@echo "Installing goreleaser..."
	@if ! command -v goreleaser >/dev/null 2>&1; then \
		go install github.com/goreleaser/goreleaser@latest; \
		echo "✅ goreleaser installed"; \
	else \
		echo "✅ goreleaser already installed"; \
	fi

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build         - Build binary for current platform"
	@echo "  build-all     - Build binaries for multiple platforms"
	@echo "  deps          - Install Go dependencies"
	@echo "  test          - Run tests"
	@echo "  test-race     - Run tests with race detection"
	@echo "  lint          - Run linter"
	@echo "  fmt           - Format code"
	@echo "  clean         - Clean build artifacts"
	@echo "  install       - Install binary to /usr/local/bin"
	@echo "  sample-config - Generate sample configuration file"
	@echo "  quick-test    - Run a quick test (requires kubeconfig)"
	@echo "  test-with-config - Run test with sample configuration"
	@echo "  dev-setup     - Set up development environment"
	@echo ""
	@echo "Release targets:"
	@echo "  release-dry-run  - Test release process without publishing"
	@echo "  snapshot         - Create snapshot release"
	@echo "  release          - Create and publish release (requires git tag)"
	@echo "  setup-goreleaser - Install goreleaser tool"
	@echo ""
	@echo "Demo targets:"
	@echo "  demo-low      - Run low-impact production demo"
	@echo "  demo-medium   - Run medium-impact production demo"
	@echo "  demo-high     - Run high-impact production demo (with confirmation)"
	@echo ""
	@echo "  version       - Show version information"
	@echo "  help          - Show this help message"