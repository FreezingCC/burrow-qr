BINARY := burrow-qr
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test vet install clean

build:
	go build -mod=vendor -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

test:
	go test -mod=vendor ./...

vet:
	go vet -mod=vendor ./...

install:
	go install -trimpath -ldflags "$(LDFLAGS)" .

clean:
	rm -f $(BINARY) $(BINARY)-*
