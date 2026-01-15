.PHONY: run test lint build

test:
	go test ./...

build:
	@go mod tidy
	@go build ./cmd/main.go

run: build
	@./main