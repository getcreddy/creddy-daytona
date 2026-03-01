.PHONY: build test test-integration clean install dev info

BINARY_NAME=creddy-daytona
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.PluginVersion=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) .

build-all:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-arm64 .

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 .

release-dev: build-all
	@echo "Pushing to ttl.sh (1h TTL)..."
	cd bin && oras push ttl.sh/$(BINARY_NAME):dev \
		$(BINARY_NAME)-linux-amd64:application/octet-stream \
		$(BINARY_NAME)-linux-arm64:application/octet-stream \
		$(BINARY_NAME)-darwin-amd64:application/octet-stream \
		$(BINARY_NAME)-darwin-arm64:application/octet-stream
	@echo "Pushed! Install with: creddy plugin install ttl.sh/$(BINARY_NAME):dev"

test-integration:
	go test -v -tags=integration ./...

test:
	go test -v ./...

clean:
	rm -rf bin/

install: build
	mkdir -p ~/.local/share/creddy/plugins
	cp bin/$(BINARY_NAME) ~/.local/share/creddy/plugins/

info: build
	./bin/$(BINARY_NAME) info

scopes: build
	./bin/$(BINARY_NAME) scopes

config-template:
	@echo '{'
	@echo '  "api_key": "daytona_...",'
	@echo '  "base_url": "https://api.daytona.io",'
	@echo '  "organization_id": ""'
	@echo '}'
