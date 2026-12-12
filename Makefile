# Author: Renatus Bernardo, Wolinet AI
.PHONY: help build-web build-web-linux build-builder start-web start-reverb start-builder test

WEB_PORT ?= 8003
REVERB_PORT ?= 8002
BUILDER_PORT ?= 8891
BUILDER_KEY ?= wolicode-local-dev-key

help: ## Show available commands
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

build-web: ## Build the Laravel Go web binary for the current host
	cd web && mkdir -p dist && go build -o dist/wolicode-macos .

build-web-linux: ## Build single static Linux amd64 binary for VPS deployment
	cd web && mkdir -p dist && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/wolicode-linux .

build-builder: ## Build the Go wolicode-builder binary for the current host
	$(MAKE) -C builder build

start-web: ## Run the Laravel Go web server
	cd web && ./dist/wolicode-macos serve --host=127.0.0.1 --port=$(WEB_PORT)

start-reverb: ## Run the built-in Go Reverb WebSocket server
	cd web && ./dist/wolicode-macos reverb:start --host=127.0.0.1 --port=$(REVERB_PORT)

start-builder: ## Run the Go wolicode-builder server
	cd builder && ./dist/wolicode-builder --host=127.0.0.1 --port=$(BUILDER_PORT) --key=$(BUILDER_KEY)

test: ## Run Go web and builder test suites
	cd web && go test ./... && go vet ./...
	$(MAKE) -C builder test
