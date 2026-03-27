BINARY := hookrelay

.PHONY: fmt test build run

fmt:
	gofmt -w cmd internal

test:
	go test ./...

build:
	go build ./cmd/$(BINARY)

run:
	go run ./cmd/$(BINARY)
