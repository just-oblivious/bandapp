# Build the bandapp server binary.
# modernc.org/sqlite is pure Go, so no cgo or cross toolchain is needed.

BINARY  := bandapp
GOOS    ?= linux
GOARCH  ?= amd64
OUT     := bin/$(BINARY)-$(GOOS)-$(GOARCH)

# Release version, from the VERSION file; embedded in the binary at build time.
VERSION ?= $(shell cat VERSION)
LDFLAGS := -s -w -X main.version=$(VERSION)

# Container image (Apple container by default; `make image CONTAINER=docker` also works).
CONTAINER ?= container
IMAGE     ?= bandapp:latest
PLATFORM  ?= linux/$(GOARCH)

# Debian package. Without a local dpkg-deb (e.g. on macOS) it is built in a container.
DEB_ARCH   ?= $(GOARCH)
COMMIT     := $(shell git rev-parse --short HEAD)
MAINTAINER ?= $(shell git config user.name) <$(shell git config user.email)>
DPKG_DEB   := $(shell command -v dpkg-deb)
DEB_ENV    := ARCH='$(DEB_ARCH)' VERSION='$(VERSION)' COMMIT='$(COMMIT)' MAINTAINER='$(MAINTAINER)'

.PHONY: all build lint image deb debs clean

# Binary plus Debian package for the same architecture.
all: build deb

build:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="$(LDFLAGS)" -o $(OUT) ./cmd/serve

# Static analysis; config in .golangci.yml.
lint:
	golangci-lint run ./...

image:
	$(CONTAINER) build --platform $(PLATFORM) --build-arg VERSION=$(VERSION) -t $(IMAGE) .

deb:
ifneq ($(DPKG_DEB),)
	$(DEB_ENV) build/package/deb/build.sh
else
	$(CONTAINER) run --rm -v '$(CURDIR)':/src -w /src \
		-e ARCH='$(DEB_ARCH)' -e VERSION='$(VERSION)' -e COMMIT='$(COMMIT)' -e MAINTAINER='$(MAINTAINER)' \
		golang:1.26 build/package/deb/build.sh
endif

# Debian packages for both supported architectures.
debs:
	$(MAKE) deb GOARCH=amd64
	$(MAKE) deb GOARCH=arm64

clean:
	rm -rf bin
