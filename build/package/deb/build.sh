#!/usr/bin/env bash
# Builds a Debian package for bandapp.
#
# Usage: build/package/deb/build.sh
#
# Environment:
#   ARCH        Debian architecture: amd64 (default) or arm64
#   VERSION     package and app version (default: contents of VERSION)
#   COMMIT      commit for the changelog (default: from git)
#   MAINTAINER  Maintainer field (default: from git config)
#   OUT_DIR     output directory (default: bin)
#
# Requires go and dpkg-deb (run `make deb` on macOS to build in a container).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
cd "$root"

ARCH=${ARCH:-amd64}
case "$ARCH" in
	amd64 | arm64) goarch=$ARCH ;;
	*) echo "unsupported ARCH: $ARCH (use amd64 or arm64)" >&2; exit 1 ;;
esac

commit=${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo unknown)}
VERSION=${VERSION:-$(cat VERSION)}

if [ -z "${MAINTAINER:-}" ]; then
	MAINTAINER="$(git config user.name 2>/dev/null || echo bandapp) <$(git config user.email 2>/dev/null || echo root@localhost)>"
fi

OUT_DIR=${OUT_DIR:-bin}
pkg=bandapp
deb="$OUT_DIR/${pkg}_${VERSION}_${ARCH}.deb"

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

echo "building $pkg $VERSION for $ARCH"

install -d "$stage/DEBIAN" "$stage/usr/bin" "$stage/usr/lib/systemd/system" \
	"$stage/usr/share/doc/$pkg" "$stage/usr/share/lintian/overrides"

CGO_ENABLED=0 GOOS=linux GOARCH=$goarch \
	go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o "$stage/usr/bin/$pkg" ./cmd/serve

install -m 0644 "$here/bandapp.service" "$stage/usr/lib/systemd/system/$pkg.service"
install -m 0644 "$here/README" "$stage/usr/share/doc/$pkg/README"
install -m 0644 "$here/lintian-overrides" "$stage/usr/share/lintian/overrides/$pkg"

# Machine-readable copyright file, from the LICENSE at the repository root.
{
	echo "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/"
	echo "Upstream-Name: $pkg"
	echo
	echo "Files: *"
	echo "Copyright: $(sed -n 's/^Copyright (c) //p' LICENSE)"
	echo "License: Expat"
	sed -n '/^Permission is hereby granted/,$p' LICENSE | sed 's/^$/./; s/^/ /'
} >"$stage/usr/share/doc/$pkg/copyright"
chmod 0644 "$stage/usr/share/doc/$pkg/copyright"

# Minimal changelog for this build.
cat <<CHANGELOG | gzip -9n >"$stage/usr/share/doc/$pkg/changelog.gz"
$pkg ($VERSION) unstable; urgency=medium

  * Build of commit ${commit:-$VERSION}.

 -- $MAINTAINER  $(date -u -R)
CHANGELOG
chmod 0644 "$stage/usr/share/doc/$pkg/changelog.gz"

for script in postinst prerm postrm; do
	install -m 0755 "$here/$script" "$stage/DEBIAN/$script"
done

installed_size=$(du -sk --exclude=DEBIAN "$stage" | cut -f1)

cat >"$stage/DEBIAN/control" <<CONTROL
Package: $pkg
Version: $VERSION
Architecture: $ARCH
Maintainer: $MAINTAINER
Installed-Size: $installed_size
Depends: adduser
Section: web
Priority: optional
Description: tracker for the live events you've been to
 A small web application to keep track of the concerts and festivals you
 visited: events, the bands that played, and the venues they took place at.
 Runs as a systemd service; put a reverse proxy in front of it.
CONTROL

(cd "$stage" && find usr -type f -exec md5sum {} + >DEBIAN/md5sums)

mkdir -p "$OUT_DIR"
dpkg-deb --root-owner-group --build "$stage" "$deb"
echo "created $deb"
