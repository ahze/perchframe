.PHONY: all ui build test check clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

all: build

ui:
	cd web && npm ci && npm run build

build: ui
	go build -trimpath -ldflags="-X main.version=$(VERSION)" -o perchframed ./cmd/perchframed

test:
	go test -race ./...

check: ui
	@test -z "$$(gofmt -l .)" || (echo "Run gofmt -w ."; exit 1)
	go vet ./...
	go test -race ./...
	cd web && npm run check

clean:
	rm -rf perchframed web/dist
