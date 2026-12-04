# Build, test and lint agent-proof. Heavy targets run in CI or the dev pod.
VERSION := $(shell cat VERSION)
COMMIT  := $(shell git rev-parse HEAD 2>/dev/null)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.PHONY: build test lint arch verify golden

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o bin/agent-proof ./cmd/agent-proof

test:
	go test -race -shuffle=on ./...

lint:
	go vet ./...
	golangci-lint run ./...

arch:
	go-arch-lint check

# golden rewrites the golden files of the output and help tests.
golden:
	go test ./cmd/agent-proof ./internal/finding -update

verify: lint arch test build
