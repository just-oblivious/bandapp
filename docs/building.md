# Building

You need Go 1.26 or later. For container images and for Debian packages on
macOS you also need [Apple container](https://github.com/apple/container) or
Docker.

The release version is set in the `VERSION` file and embedded in the binary
at build time (`-ldflags "-X main.version=..."`). Builds without these flags,
such as `go run`, report `dev`. Override the version for a single build with
`make VERSION=1.32.1 ...`.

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
| `make lint`                | runs golangci-lint (see [development.md](development.md#linting-and-tests)) |
| `make clean`               | removes `bin/`                                 |

The binary is static (`CGO_ENABLED=0`), so cross-compiling needs no extra
toolchain.

`make deb` runs `build/package/deb/build.sh` directly when `dpkg-deb` is
installed. Without it, as on macOS, it runs the script in a `golang:1.26`
container. Apple `container` is used by default; use Docker with
`make deb CONTAINER=docker` (the same works for `make image`).

## Releasing

1. Set the new version in `VERSION`, and update the version shown in the
   examples in the README, [deployment.md](deployment.md) and this file.
2. Commit as `chore: release <version>`.
3. Tag the commit as `v<version>` and push it, e.g.
   `git tag v1.33 && git push origin main v1.33`.
4. The [release workflow](../.github/workflows/release.yml) then runs the
   tests, builds the linux binaries and Debian packages for amd64 and arm64,
   and publishes them with a `SHA256SUMS` file as a GitHub release. It fails
   if the tag doesn't match `VERSION`.
5. Install the package on the server as described under
   [Deployment](deployment.md).

Without GitHub, build the package locally with `make deb` instead.

The [lint workflow](../.github/workflows/lint.yml) runs golangci-lint on
every push to `main` and on pull requests.
