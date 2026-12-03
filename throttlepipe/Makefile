.PHONY: all fmt build run test vet check

all: check build

fmt:
	gofmt -w cmd internal

build:
	go build -o bin/throttlepipe ./cmd/throttlepipe

run:
	go run ./cmd/throttlepipe

test:
	go test -race -timeout 60s ./...

vet:
	go vet ./...

check: test vet
