#!/bin/sh
# Starts the demo from nothing: F12, its two proxies, the apps and the visitors. Needs Docker and openssl.
#   ./start.sh         then open https://localhost:8181 as anna, with the password from world.mjs
#   ./start.sh stop    removes everything again
# CONTROL_IMAGE and DATA_IMAGE choose other images than the published ones.
set -eu
cd "$(dirname "$0")"
docker compose --profile seed down -v --remove-orphans
[ "${1:-}" != stop ] || exit 0
certificate=$(mktemp -d)
trap 'rm -rf "$certificate"' EXIT
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 90 -subj "/CN=*.example.com" \
	-addext "subjectAltName=DNS:*.example.com" -keyout "$certificate/key" -out "$certificate/chain" 2>/dev/null
docker compose up -d control apps
for _ in $(seq 60); do
	SETUP_CODE=$(docker compose logs control | sed -n 's/.*code=\([^[:space:]]*\).*/\1/p' | tail -1)
	[ -z "$SETUP_CODE" ] || break
	sleep 1
done
CHAIN=$(cat "$certificate/chain") KEY=$(cat "$certificate/key")
export SETUP_CODE CHAIN KEY
docker compose run --rm seed
code() { docker compose exec -T control f12 node token create -name "$1" -address control | tail -1; }
CODE_1=$(code edge-1) CODE_2=$(code edge-2)
export CODE_1 CODE_2
docker compose up -d edge-1 edge-2 visitors
