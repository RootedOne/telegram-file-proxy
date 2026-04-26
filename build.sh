#!/bin/bash

# Build script for the S3 File Proxy API

set -e

echo "🔨 Building S3 File Proxy API..."

# Check if go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+"
    exit 1
fi

# Download dependencies
echo "📦 Downloading dependencies..."
go mod download

# Run tests (if any)
if [ -d "tests" ] || [ -f "*_test.go" ]; then
    echo "🧪 Running tests..."
    go test ./...
fi

# Build the application
echo "🏗️ Building binary..."
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/api

echo "✅ Build complete! Binary: ./api-server"
