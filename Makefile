BINARY      ?= litegocli
PKG         := github.com/peter/litegocli
LDFLAGS     := -s -w -X $(PKG)/internal/app.Version=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build run test vet tidy clean install lint

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

run: build
	./$(BINARY)

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

install:
	CGO_ENABLED=0 go install -trimpath -ldflags "$(LDFLAGS)" .

lint:
	gofmt -l . | tee /tmp/litegocli.gofmt && \
		test ! -s /tmp/litegocli.gofmt
	go vet ./...

clean:
	rm -f $(BINARY)
