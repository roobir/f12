#!/bin/sh
# Updates a real F12 container from inside, under load. Needs Go and Docker.
# With DIR given, only prepares image inputs and binaries there (to run Docker on another host).
set -eu
cd "$(dirname "$0")/../.."
work=${1:-$(mktemp -d)}
arch=${GOARCH:-$(go env GOARCH)}
GOOS='' GOARCH='' go run ./cmd/f12-release keygen -key "$work/key" >"$work/key.pub" # a throw-away key
F12_RELEASE_KEYS=$(cat "$work/key.pub")
export F12_RELEASE_KEYS GOOS=linux GOARCH="$arch"
echo "Test release." >"$work/notes"
release() { # version command: signs a build of command as f12 VERSION
	mkdir -p "$work/$1"
	F12_VERSION=$1 scripts/build.sh "$work/$1" "$2"
	mv "$work/$1/$2" "$work/$1/f12-linux-$arch"
	GOOS='' GOARCH='' go run ./cmd/f12-release sign -key "$work/key" -dir "$work/$1" -version "$1" -engine "$(cat ENGINE)" -changelog "$work/notes"
}
release 0.1.1 f12
release 0.1.2 f12-release # exits at once when started as f12
# Firewall rules that find only the word zebra.
rules="$work/rules-4.99.0"
mkdir -p "$rules/rules"
echo 4.99.0 >"$rules/VERSION"
echo "SecRule ARGS \"@contains zebra\" \"id:942999,phase:2,deny,status:403,t:none,msg:'A zebra'\"" >"$rules/rules/ZEBRA.conf"
GOOS='' GOARCH='' go run ./cmd/f12-release rules -key "$work/key" -dir "$rules" -min 0.1.0 -changelog "$work/notes"
CGO_ENABLED=0 go test -c -o "$work/upgrade.test" ./test/upgrade
[ $# -eq 0 ] || exit 0
for target in aio control-plane data-plane; do
	docker build -q -f deploy/docker/Dockerfile --target "$target" --build-arg F12_VERSION=0.1.0 --build-arg F12_RELEASE_KEYS="$F12_RELEASE_KEYS" -t "f12-$target:upgrade-test" .
done
export CONTROL_IMAGE=f12-control-plane:upgrade-test DATA_IMAGE=f12-data-plane:upgrade-test POSTGRES_IMAGE=postgres:18.7-alpine3.25
exec test/upgrade/drive.sh "$work" f12-aio:upgrade-test
