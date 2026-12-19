.PHONY: build build-sdk build-all run dev test clean lint tidy web-dev web-build landing-rules docker-build docker-push

BINARY_NAME=google-console-seo-geo
SDK_BINARY=seo-crawler

build:
	go build -o bin/$(BINARY_NAME) ./cmd/server

build-sdk:
	go build -o bin/$(SDK_BINARY) ./cmd/seo-crawler

build-all: build build-sdk

run: build
	./bin/$(BINARY_NAME)

dev:
	go run ./cmd/server

test:
	go test ./... -v -count=1

lint:
	go vet ./...

tidy:
	go mod tidy

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

landing-rules:
	cd landing && node generate-rule-pages.js

clean:
	go clean
	-rm -rf bin 2>/dev/null || rd /s /q bin 2>nul || true
	-rm -f data.db 2>/dev/null || del data.db 2>nul || true

# Docker image (see CHANGELOG.md for versions)
IMAGE ?= monzal/google-console-seo-geo
VERSION ?= $(shell sed -n 's/^## \[\([0-9][^]]*\)\].*/\1/p' CHANGELOG.md | head -1)

docker-build:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

docker-push:
	docker buildx build --platform linux/amd64,linux/arm64 --build-arg VERSION=$(VERSION) \
		-t $(IMAGE):$(VERSION) -t $(IMAGE):latest --push .
