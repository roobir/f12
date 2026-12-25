#!/bin/sh
# Builds the files of a release: scripts/release.sh OUTDIR [ARCH...] (default: amd64 arm64).
# Per architecture: f12_linux_ARCH.tar.gz, the package for deploy/lxc, and f12-linux-ARCH, the
# program that installations update themselves to. It comes out of the package, so both are the same.
# Needs only Docker. Signing is a separate step without a network; see docs/releasing.md.
set -eu
mkdir -p "$1"
out=$(cd "$1" && pwd)
shift
[ $# -gt 0 ] || set -- amd64 arm64
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for arch in "$@"; do
	docker buildx build -f deploy/docker/Dockerfile --target package --platform "linux/$arch" \
		--build-arg F12_VERSION="${F12_VERSION:-}" --build-arg F12_RELEASE_KEYS="${F12_RELEASE_KEYS:-}" \
		--output "type=tar,dest=$work/package.tar" .
	tar -xOf "$work/package.tar" lib/f12 >"$out/f12-linux-$arch"
	chmod 0755 "$out/f12-linux-$arch"
	gzip -9 -n -c "$work/package.tar" >"$out/f12_linux_$arch.tar.gz"
	echo "$out/f12_linux_$arch.tar.gz"
done
