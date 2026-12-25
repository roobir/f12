#!/bin/sh
# Downloads the Core Rule Set that comes with F12: scripts/fetch-rules.sh DIR [TESTSDIR]
# TESTSDIR also gets the rule set's own regression tests (needs git).
# The checksum was taken after checking the signature of the project's release key,
# 36006F0E0BA167832158821138EEACA1AB8A6E72.
set -eu
version=4.25.3
sha256=1cadbaa1fd9b916d0f55a7645a64912695bbfaa9468700c41e4dae01c96dc3c7
commit=4e35c7cbd92487a2c98d5dda0ed8178965f24775
source=https://github.com/coreruleset/coreruleset

mkdir -p "$1"
archive=$(mktemp)
trap 'rm -f "$archive"' EXIT
if command -v curl >/dev/null; then
	curl -fsSL --proto '=https' --retry 3 -o "$archive" "$source/releases/download/v$version/coreruleset-$version-minimal.tar.gz"
else
	wget -q -O "$archive" "$source/releases/download/v$version/coreruleset-$version-minimal.tar.gz"
fi
echo "$sha256  $archive" | sha256sum -c - >/dev/null
tar -xzf "$archive" -C "$1" --strip-components=1
echo "$version" >"$1/VERSION"

[ $# -gt 1 ] || exit 0
git clone --quiet --depth 1 --branch "v$version" -c advice.detachedHead=false "$source.git" "$2"
[ "$(git -C "$2" rev-parse HEAD)" = "$commit" ] || { echo "The tag v$version was moved" >&2; exit 1; }
