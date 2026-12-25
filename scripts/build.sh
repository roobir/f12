#!/bin/sh
# Builds static F12 binaries: scripts/build.sh OUTDIR COMMAND... (GOOS and GOARCH as usual).
# no_fs_access: the attack filter must never write bodies to disk, which is read-only anyway.
# The image and the release pipeline both use this script, so their binaries are identical.
set -eu
out=$1
shift
cd "$(dirname "$0")/.."
package=github.com/roobir/f12/internal/release
keys=${F12_RELEASE_KEYS:-$(grep -v '^#' deploy/release-keys.txt | paste -sd, -)}
version=${F12_VERSION:-$(cat VERSION)}
for command in "$@"; do
	if [ "$command" = f12 ] && [ ! -f web/dist/index.html ]; then
		echo "Build the interface first: (cd web && npm ci && npm run build)" >&2
		exit 1
	fi
	CGO_ENABLED=0 go build -tags no_fs_access -trimpath -buildvcs=false -o "$out/$command" \
		-ldflags "-s -w -X $package.Current=$version -X $package.Engine=$(cat ENGINE) -X $package.trusted=$keys" \
		"./cmd/$command"
done
