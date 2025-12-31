# Makefile for ProgressTrack

BINARY_NAME ?= ptrack
INSTALL_PATH ?= /usr/local/bin
GO_FILES := $(shell find . -name '*.go' -type f)

.PHONY: all build clean install uninstall test help run

all: build ## Build the project

build: ## Build the binary
	@echo "🔨 Building ProgressTrack..."
	@go build -o $(BINARY_NAME) ./cmd/ptrack
	@echo "✅ Build successful! Binary: $(BINARY_NAME)"
	@echo ""
	@echo "💡 To run: ./$(BINARY_NAME)"
	@echo "💡 To install globally: make install"

clean: ## Remove built binaries and temporary files
	@echo "🧹 Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f ptrack-*
	@rm -f gametrack gametrack-*
	@echo "✅ Clean complete!"

install: build ## Install the binary to system path (requires sudo)
	@echo "📦 Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo cp $(BINARY_NAME) $(INSTALL_PATH)/
	@sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "✅ Installed successfully!"
	@echo ""
	@echo "You can now use '$(BINARY_NAME)' from anywhere."
	@echo ""
	@echo "📂 Database location:"
	@echo "  Default: ~/.progresstrack/data.json"
	@echo "  Custom:  Set PROGRESSTRACK_DB environment variable"
	@echo ""
	@echo "Example:"
	@echo "  export PROGRESSTRACK_DB=/path/to/your/database"

install-user: build ## Install the binary to user's local bin (no sudo required)
	@echo "📦 Installing $(BINARY_NAME) to ~/.local/bin..."
	@mkdir -p ~/.local/bin
	@cp $(BINARY_NAME) ~/.local/bin/
	@chmod +x ~/.local/bin/$(BINARY_NAME)
	@echo "✅ Installed successfully!"
	@echo ""
	@echo "⚠️  Make sure ~/.local/bin is in your PATH"
	@echo "Add this to your ~/.bashrc or ~/.zshrc:"
	@echo '  export PATH="$$HOME/.local/bin:$$PATH"'
	@echo ""
	@echo "You can now use '$(BINARY_NAME)' from anywhere."

uninstall: ## Uninstall the binary from system path
	@echo "🗑️  Uninstalling from $(INSTALL_PATH)..."
	@sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "✅ Uninstalled!"

uninstall-user: ## Uninstall the binary from user's local bin
	@echo "🗑️  Uninstalling from ~/.local/bin..."
	@rm -f ~/.local/bin/$(BINARY_NAME)
	@echo "✅ Uninstalled!"

test: ## Run tests
	@echo "🧪 Running tests..."
	@go test -v ./...

run: build ## Build and run the application
	@./$(BINARY_NAME)

fmt: ## Format Go code
	@echo "🎨 Formatting code..."
	@go fmt ./...
	@echo "✅ Format complete!"

lint: ## Run golangci-lint (requires golangci-lint to be installed)
	@echo "🔍 Running linter..."
	@golangci-lint run

deps: ## Download dependencies
	@echo "📦 Downloading dependencies..."
	@go mod download
	@echo "✅ Dependencies downloaded!"

tidy: ## Tidy go.mod
	@echo "🧹 Tidying go.mod..."
	@go mod tidy
	@echo "✅ Tidy complete!"

help: ## Show this help message
	@echo "🎯 ProgressTrack - Makefile commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "📚 Common workflows:"
	@echo "  make build                 # Build the binary"
	@echo "  make install               # Install globally (requires sudo)"
	@echo "  make install-user          # Install for current user only"
	@echo "  make clean                 # Clean build artifacts"
	@echo "  make test                  # Run tests"
	@echo ""

.DEFAULT_GOAL := help
