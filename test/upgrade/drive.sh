#!/bin/sh
# Runs the prepared upgrade test: drive.sh DIR IMAGE [test flags]. Needs only Docker.
set -eu
dir=$1 image=$2
shift 2
network=f12-upgrade-test
docker network create "$network" >/dev/null
trap 'docker network rm "$network" >/dev/null' EXIT
docker run --rm --name f12-upgrade-driver --network "$network" -v "$dir:/work:ro" -v "${DOCKER_SOCKET:-/var/run/docker.sock}:/var/run/docker.sock" \
	-e F12_IMAGE="$image" -e F12_CONTROL_IMAGE="${CONTROL_IMAGE:-}" -e F12_DATA_IMAGE="${DATA_IMAGE:-}" -e F12_POSTGRES_IMAGE="${POSTGRES_IMAGE:-}" -e F12_RUN_ARGS="${RUN_ARGS:-}" -e F12_NETWORK="$network" -e F12_RELEASES=/work docker:29-cli /work/upgrade.test -test.v -test.timeout 180s "$@"
