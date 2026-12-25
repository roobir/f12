#!/bin/sh
# Builds the attack filter for Envoy: scripts/build-module.sh OUTDIR (GOOS, GOARCH and CC as usual).
# no_fs_access: uploaded files are inspected in memory and never written to disk.
# It is a shared library with cgo, so another architecture than this one needs a cross compiler.
set -eu
out=$1
cd "$(dirname "$0")/.."
CGO_ENABLED=1 go build -tags no_fs_access -trimpath -buildvcs=false -buildmode=c-shared -ldflags "-s -w" -o "$out/libf12waf.so" ./plugins/coraza
rm -f "$out/libf12waf.h"
