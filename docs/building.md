# Building

You need Go 1.26 or later. For container images and for Debian packages on
macOS you also need [Apple container](https://github.com/apple/container) or
Docker.

The release version is set in the `VERSION` file and embedded in the binary
at build time (`-ldflags "-X main.version=..."`). Builds without these flags,
such as `go run`, report `dev`. Override the version for a single build with
`make VERSION=1.37.1 ...`.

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
   `git tag v1.38 && git push origin main v1.38`.
4. The [release workflow](../.github/workflows/release.yml) then runs the
   tests, builds the linux binaries and Debian packages for amd64 and arm64,
   and publishes them with a `SHA256SUMS` file as a GitHub release. It fails
   if the tag doesn't match `VERSION`. A second job then publishes the
   packages as a signed [apt repository](deployment.md#apt-repository) on
   GitHub Pages.
5. Upgrade the server with `sudo apt update && sudo apt upgrade`, or install
   the package as described under [Deployment](deployment.md).

### apt repository

`build/package/apt/build.sh <dir>` turns a directory of `.deb` files into a
flat apt repository and signs it. The [apt workflow](../.github/workflows/apt.yml)
runs it on a release's packages and deploys the result to `/apt` on GitHub
Pages, so it only holds that version; older packages stay on the GitHub
releases. The release workflow runs it for each new release. To publish a
release again, run it by hand (`gh workflow run apt.yml`, optionally with
`-f tag=v1.37`; the latest release by default).

The repository is signed with a dedicated ed25519 key, fingerprint
`7A0CCE89090C66B3EEDA181F07F5A36DD3456B5E`. Its public key is
[`build/package/apt/bandapp.asc`](../build/package/apt/bandapp.asc), and the
private key is the `APT_SIGNING_KEY` repository secret; the script refuses a
secret that doesn't match the public key. It needs, once:

- the `APT_SIGNING_KEY` secret, holding the ASCII-armored private key
- GitHub Pages enabled with "GitHub Actions" as its source
- a deployment rule on the `github-pages` environment that allows tags
  matching `v*`, since Pages only deploys from `main` by default

To replace the key, commit the new public key as `bandapp.asc`, update the
secret and the fingerprint above, and tell users to download the key again.

Without GitHub, build the package locally with `make deb` instead.

The [lint workflow](../.github/workflows/lint.yml) runs golangci-lint on
every push to `main` and on pull requests.
