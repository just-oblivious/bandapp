# Building

You need Go 1.26 or later. For container images and for Debian packages on
macOS you also need [Apple container](https://github.com/apple/container) or
Docker.

The release version is set in the `VERSION` file and embedded in the binary
at build time (`-ldflags "-X main.version=..."`). Builds without these flags,
such as `go run`, report `dev`. Override the version for a single build with
`make VERSION=1.13.1 ...`.

| Command                    | Output                                         |
|----------------------------|------------------------------------------------|
| `make build`               | `bin/bandapp-linux-amd64`                      |
| `make build GOARCH=arm64`  | `bin/bandapp-linux-arm64`                      |
| `make build GOOS=darwin GOARCH=arm64` | `bin/bandapp-darwin-arm64` (local macOS binary) |
| `make deb`                 | `bin/bandapp_<version>_amd64.deb`              |
| `make deb GOARCH=arm64`    | `bin/bandapp_<version>_arm64.deb`              |
| `make debs`                | Debian packages for amd64 and arm64            |
| `make all`                 | binary and Debian package for `GOARCH`         |
| `make image`               | container image `bandapp:latest`               |
| `make clean`               | removes `bin/`                                 |

The binary is static (`CGO_ENABLED=0`), so cross-compiling needs no extra
toolchain.

`make deb` runs `build/package/deb/build.sh` directly when `dpkg-deb` is
installed. Without it, as on macOS, it runs the script in a `golang:1.26`
container. Apple `container` is used by default; use Docker with
`make deb CONTAINER=docker` (the same works for `make image`).

## Releasing

1. Set the new version in `VERSION`, and update the version shown in the
   examples in the README and in this file.
2. Commit as `chore: release <version>`.
3. Build the package for the server, e.g. `make deb`, and install it as
   described under [Deployment](../README.md#deployment).
