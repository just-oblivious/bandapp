# syntax=docker/dockerfile:1

# ---- build ----
FROM --platform=$BUILDPLATFORM golang:1.26 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# modernc.org/sqlite is pure Go, so the binary is built static and can be
# cross-compiled for the target platform without cgo.
ARG TARGETOS=linux
ARG TARGETARCH
# Defaults to the VERSION file when no --build-arg VERSION is given.
ARG VERSION
RUN v=${VERSION:-$(cat VERSION)} && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=$v" -o /out/bandapp ./cmd/serve

# Data directory, owned by the distroless nonroot user (uid 65532).
RUN mkdir -p /out/data && chown 65532:65532 /out/data

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/bandapp /bandapp
COPY --from=build --chown=65532:65532 /out/data /data

ENV BANDAPP_DB=/data/app.db \
    BANDAPP_ADDR=:8080

VOLUME /data
EXPOSE 8080
USER nonroot:nonroot

ENTRYPOINT ["/bandapp"]
