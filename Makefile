.PHONY: build run test clean help

# Default target
help:
	@echo "📝 SnipTest - Available commands:"
	@echo ""
	@echo "  make build    - Build the application"
	@echo "  make run      - Build and run the server"
	@echo "  make test     - Run API tests (server must be running)"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make help     - Show this help message"
	@echo ""

# Build the application
build:
	@echo "🔨 Building sniptest..."
	@go build -o sniptest main.go
	@echo "✅ Build complete!"

# Run the server
run: build
	@echo "🚀 Starting server..."
	@./sniptest

# Run tests (requires server to be running in another terminal)
test:
	@echo "🧪 Running tests..."
	@./test.sh

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -f sniptest
	@go clean
	@echo "✅ Clean complete!"
