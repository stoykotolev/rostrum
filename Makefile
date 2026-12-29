.PHONY: build build-linux test

build:
	go build -o bin/ ./cmd/...

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/rostrumd-linux-aarch64 ./cmd/rostrumd
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/rostrumd-linux-x86_64 ./cmd/rostrumd

test:
	go test ./...
