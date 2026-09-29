.PHONY: start lint fix format tidy upgrade build

BINARY_NAME=kiw
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
# Prod flags: stamp version, strip symbols/debug (-s -w), drop local paths.
# Dev (run/air) stays unstripped for readable traces and faster builds.
BUILD_FLAGS=-trimpath -ldflags "-X main.version=$(VERSION) -s -w"


start:
	APP_ENV=production ./bin/$(BINARY_NAME)

lint:
	golangci-lint run ./...

fix:
	golangci-lint run --fix ./...

format:
	golangci-lint fmt ./...

tidy:
	go mod tidy

upgrade:
	rm go.sum && go get -u ./... && go mod tidy

build:
	go build $(BUILD_FLAGS) -o ./bin/$(BINARY_NAME) .