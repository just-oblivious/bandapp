# Build the bandapp server binary.
# modernc.org/sqlite is pure Go, so no cgo or cross toolchain is needed.

BINARY  := bandapp
GOOS    ?= linux
GOARCH  ?= amd64
OUT     := bin/$(BINARY)-$(GOOS)-$(GOARCH)

# Container image (Apple container by default; `make image CONTAINER=docker` also works).
CONTAINER ?= container
IMAGE     ?= bandapp:latest
PLATFORM  ?= linux/$(GOARCH)

# Debian package. Without a local dpkg-deb (e.g. on macOS) it is built in a container.
DEB_ARCH   ?= $(GOARCH)
COMMIT     := $(shell git rev-parse --short HEAD)
VERSION    ?= 0.1.0~git$(shell date -u +%Y%m%d).$(COMMIT)
MAINTAINER ?= $(shell git config user.name) <$(shell git config user.email)>
DPKG_DEB   := $(shell command -v dpkg-deb)
DEB_ENV    := ARCH='$(DEB_ARCH)' VERSION='$(VERSION)' COMMIT='$(COMMIT)' MAINTAINER='$(MAINTAINER)'

.PHONY: build image deb clean

build:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(OUT) ./cmd/serve

image:
	$(CONTAINER) build --platform $(PLATFORM) -t $(IMAGE) .

deb:
ifneq ($(DPKG_DEB),)
	$(DEB_ENV) build/package/deb/build.sh
else
	$(CONTAINER) run --rm -v '$(CURDIR)':/src -w /src \
		-e ARCH='$(DEB_ARCH)' -e VERSION='$(VERSION)' -e COMMIT='$(COMMIT)' -e MAINTAINER='$(MAINTAINER)' \
		golang:1.26 build/package/deb/build.sh
endif

clean:
	rm -rf bin
