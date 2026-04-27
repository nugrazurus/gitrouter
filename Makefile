.PHONY: build clean install test lint help

# Binary name
BINARY := gitrouter

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Build directory
BUILD_DIR := ./bin

# Version (can be overridden with make VERSION=x.y.z)
VERSION ?= dev

# Default target
all: build

## build: Build the binary
build:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY) -ldflags="-X 'main.version=$(VERSION)'" ./cmd/gitrouter

## build-local: Build binary in current directory
build-local:
	$(GOBUILD) -o $(BINARY) ./cmd/gitrouter

## clean: Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY)

## install: Install binary to system
install: build
	cp $(BUILD_DIR)/$(BINARY) /usr/local/bin/

## uninstall: Remove binary from system
uninstall:
	rm -f /usr/local/bin/$(BINARY)

## test: Run tests
test:
	$(GOTEST) -v ./...

## test-cover: Run tests with coverage
test-cover:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

## lint: Run linter
lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed" && exit 1)
	golangci-lint run ./...

## tidy: Tidy go modules
tidy:
	$(GOMOD) tidy

## deps: Install dependencies
deps:
	$(GOGET) ./...

## release: Build release binaries for multiple platforms
release: clean
	mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 -ldflags="-X 'main.version=$(VERSION)'" ./cmd/gitrouter
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 -ldflags="-X 'main.version=$(VERSION)'" ./cmd/gitrouter
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 -ldflags="-X 'main.version=$(VERSION)'" ./cmd/gitrouter
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY)-linux-arm64 -ldflags="-X 'main.version=$(VERSION)'" ./cmd/gitrouter

## help: Show this help message
help:
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':'