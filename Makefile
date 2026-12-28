.PHONY: build test

build:
	go build -o bin/ ./cmd/...

test:
	go test ./...
