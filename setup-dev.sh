#!/bin/bash

# Development setup script

set -e

echo "🚀 Setting up Telegram File Proxy Bot for development..."

# Check Go version
echo "📋 Checking Go version..."
GO_VERSION=$(go version | awk '{print $3}')
echo "✅ Go version: $GO_VERSION"

# Download dependencies
echo "📦 Downloading dependencies..."
go mod download
go mod tidy

# Install dev tools
echo "🛠️  Installing development tools..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/tools/cmd/goimports@latest

# Create directories
echo "📁 Creating required directories..."
mkdir -p downloads
mkdir -p logs

# Copy environment file
if [ ! -f .env ]; then
    echo "📝 Creating .env from template..."
    cp .env.example .env
    echo "⚠️  Please edit .env with your configuration"
fi

# Run tests
echo "🧪 Running tests..."
go test -v ./...

echo "✅ Setup complete!"
echo ""
echo "📖 Next steps:"
echo "  1. Edit .env with your Telegram token and S3 credentials"
echo "  2. Run: go run ./cmd/bot"
echo "  3. Or use Docker: docker-compose up --build"
echo ""
