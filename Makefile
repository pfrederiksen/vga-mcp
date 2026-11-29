.PHONY: build test lint clean install check help

build:
	go build -o bin/vga-mcp ./cmd/vga-mcp

test:
	go test -v -race -coverprofile=coverage.out ./...

test-integration:
	go test -v -tags=integration ./internal/scraper/

lint:
	golangci-lint run

clean:
	rm -f coverage.out
	rm -rf bin/ dist/

install:
	go install ./cmd/vga-mcp

check: test lint

help:
	@echo "Targets: build test test-integration lint clean install check"

.DEFAULT_GOAL := help
