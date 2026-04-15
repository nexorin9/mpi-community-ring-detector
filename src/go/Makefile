# Makefile for mpi-ring-detector Golang engine

BINARY_NAME=mpi-ring-detect
BUILD_DIR=.
GO_FILES=$(shell find . -name '*.go' -type f)

# Default target
all: build

# Build the main binary
build:
	cd $(BUILD_DIR) && go build -o $(BINARY_NAME) ./cmd/detect

# Build with verbose output
build-verbose:
	cd $(BUILD_DIR) && go build -v -o $(BINARY_NAME) ./cmd/detect

# Run tests
test:
	cd $(BUILD_DIR) && go test ./...

# Run tests with coverage
test-coverage:
	cd $(BUILD_DIR) && go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Format code
fmt:
	cd $(BUILD_DIR) && go fmt ./...

# Run linter
lint:
	cd $(BUILD_DIR) && golangci-lint run ./...

# Install dependencies
deps:
	cd $(BUILD_DIR) && go mod download
	cd $(BUILD_DIR) && go mod tidy

# Run the binary (for testing)
run: build
	./$(BINARY_NAME) --help

# Cross-compile for Windows
build-windows:
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME).exe ./cmd/detect

# Run benchmarks
benchmark:
	cd $(BUILD_DIR) && go test -bench=. -benchmem ./...

# Run specific benchmark (e.g., make benchmark-graph-build)
benchmark-%:
	cd $(BUILD_DIR) && go test -bench="Benchmark$*" -benchmem ./...

# Run large scale benchmark test
benchmark-large:
	cd $(BUILD_DIR) && go test -run=Test50000ScalePerformance -benchmem -v ./...

# Run CPU profiling benchmark
benchmark-cpu:
	cd $(BUILD_DIR) && go test -bench=. -benchmem -cpuprofile=cpu.prof ./...
	go tool pprof -http=:8080 cpu.prof

# Run memory profiling benchmark
benchmark-mem:
	cd $(BUILD_DIR) && go test -bench=. -benchmem -memprofile=mem.prof ./...
	go tool pprof -http=:8080 mem.prof

# Generate performance report
performance-report:
	cd $(BUILD_DIR) && go test -run=TestPerformanceReport -v ./...

.PHONY: all build build-verbose test test-coverage clean fmt lint deps run build-windows benchmark benchmark-% benchmark-large benchmark-cpu benchmark-mem performance-report