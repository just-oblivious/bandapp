#!/usr/bin/env bash
# Turns a directory of bandapp .deb files into a signed flat apt repository.
#
# Usage: build/package/apt/build.sh <dir>
#
# Environment:
#   APT_SIGNING_KEY  ASCII-armored private key that signs the repository. Its
#                    public key must be build/package/apt/bandapp.asc.
#
# Writes Packages, Packages.gz, Release, InRelease and Release.gpg next to the
# packages, plus the public key as bandapp.asc (armored) and bandapp.gpg
# (binary) for users to download.
#
# Requires apt-ftparchive (apt-utils) and gpg.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
dir=${1:?usage: $0 <dir>}

if [ -z "${APT_SIGNING_KEY:-}" ]; then
	echo "APT_SIGNING_KEY is not set" >&2
	exit 1
fi
if ! compgen -G "$dir/*.deb" >/dev/null; then
	echo "no .deb files in $dir" >&2
	exit 1
fi

export GNUPGHOME
GNUPGHOME=$(mktemp -d)
trap 'rm -rf "$GNUPGHOME"' EXIT

fingerprint() { gpg --quiet --show-keys --with-colons "$1" | awk -F: '/^fpr/ { print $10; exit }'; }

printf '%s\n' "$APT_SIGNING_KEY" >"$GNUPGHOME/key.asc"
want=$(fingerprint "$here/bandapp.asc")
got=$(fingerprint "$GNUPGHOME/key.asc")
if [ "$want" != "$got" ]; then
	echo "signing key $got does not match bandapp.asc ($want)" >&2
	exit 1
fi
gpg --batch --quiet --import "$GNUPGHOME/key.asc"

cd "$dir"

apt-ftparchive packages . >Packages
gzip -9nk Packages

# Write Release elsewhere first, or it would list itself.
apt-ftparchive \
	-o APT::FTPArchive::Release::Origin=bandapp \
	-o APT::FTPArchive::Release::Label=bandapp \
	-o APT::FTPArchive::Release::Suite=stable \
	-o APT::FTPArchive::Release::Architectures="amd64 arm64" \
	-o APT::FTPArchive::Release::Description="bandapp packages" \
	release . >"$GNUPGHOME/Release"
mv "$GNUPGHOME/Release" Release

sign=(gpg --batch --yes --local-user "$want")
"${sign[@]}" --clearsign --output InRelease Release
"${sign[@]}" --armor --detach-sign --output Release.gpg Release

cp "$here/bandapp.asc" bandapp.asc
gpg --dearmor <bandapp.asc >bandapp.gpg

echo "signed apt repository in $dir with $want"
