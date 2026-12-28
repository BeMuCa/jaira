GO ?= go

.PHONY: build test race lint

build:
	$(GO) build -o toolshed ./cmd/toolshed

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

lint:
	test -z "$$(gofmt -l .)"
	$(GO) vet ./...
