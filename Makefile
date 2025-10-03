# Kimai Terminal Makefile

.PHONY: build clean test install run help

# Default target
all: build

# Build the application
build:
	@echo "Building Kimai Terminal..."
	go build -o k main_new.go

# Build for different platforms
build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o k-linux main_new.go

build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o k.exe main_new.go

build-macos:
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o k-macos main_new.go

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f k k-linux k.exe k-macos

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -cover ./...

# Install the application globally
install:
	@echo "Installing Kimai Terminal globally..."
	go install .

# Run the application
run: build
	@echo "Running Kimai Terminal..."
	./k

# Run specific command
run-projects: build
	./k projects

run-ls: build
	./k ls

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-windows - Build for Windows"
	@echo "  build-macos   - Build for macOS"
	@echo "  clean         - Clean build artifacts"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  install       - Install globally"
	@echo "  run           - Run the application"
	@echo "  run-projects  - Run 'k projects' command"
	@echo "  run-ls        - Run 'k ls' command"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  deps          - Download dependencies"
	@echo "  help          - Show this help"
