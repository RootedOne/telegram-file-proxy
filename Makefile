#!/bin/bash

# Makefile for common tasks

.PHONY: help build run test docker-build docker-up docker-down clean lint fmt

help:
	@echo "Available commands:"
	@echo "  make build        - Build the API server binary"
	@echo "  make run          - Run the API server locally"
	@echo "  make test         - Run tests"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-up    - Start Docker Compose"
	@echo "  make docker-down  - Stop Docker Compose"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make lint         - Run linter"
	@echo "  make fmt          - Format code"

build:
	go build -o api-server ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v ./...

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

clean:
	rm -f api-server
	rm -rf downloads/
	rm -rf logs/

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...
	goimports -w .

install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
