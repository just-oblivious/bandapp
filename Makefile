# Build the bandapp server binary.
# modernc.org/sqlite is pure Go, so no cgo or cross toolchain is needed.

BINARY  := bandapp
GOOS    ?= linux
GOARCH  ?= amd64
OUT     := bin/$(BINARY)-$(GOOS)-$(GOARCH)

.PHONY: build clean

build:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(OUT) ./cmd/serve

clean:
	rm -rf bin
