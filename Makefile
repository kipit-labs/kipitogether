BIN := bin/kipitrip
VERSION ?= $(shell cat VERSION 2>/dev/null || echo dev)
export CGO_ENABLED := 0
# Only goes up: raise it when coverage does.
COVERAGE_FLOOR := 93.5
GOLANGCI_LINT_VERSION := v2.15.0

.PHONY: all build test cover lint docker clean

all: build

build:
	go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o $(BIN) ./cmd/kipitrip

test:
	go test ./...

# Every test with the race detector and coverage of internal/; fails under COVERAGE_FLOOR.
cover:
	CGO_ENABLED=1 go test -race -coverpkg=./internal/... -coverprofile=cover.out ./...
	@go tool cover -func=cover.out | awk -v floor=$(COVERAGE_FLOOR) '/^total:/ { sub("%", "", $$3); print "coverage " $$3 "% (floor " floor "%)"; if ($$3 + 0 < floor) exit 1 }'

# gofmt, vet, the layer rules and file length (.golangci.yml).
lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run

docker:
	docker build --build-arg VERSION=$(VERSION) -t kipitrip -t ghcr.io/kipit-labs/kipitrip:dev .

clean:
	rm -rf bin
