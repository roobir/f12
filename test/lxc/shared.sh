#!/bin/bash
# Tests deploy/lxc/share.sh with two F12 hosts and a real Keepalived: test/lxc/shared.sh PACKAGE
# Run it as root on a Linux machine with keepalived, python3 and curl. Each host gets a network and a file system of its
# own, which are gone afterwards. It takes about a minute and says how long the address was away.
set -euo pipefail
cd "$(dirname "$0")/../.."
package=$(realpath "$1") work=$(mktemp -d) shared=198.51.100.20 loop=''
chmod 755 "$work"

clean() {
	set +e
	[ -z "$loop" ] || kill "$loop"
	for host in a b; do
		ip netns pids "f12-$host" | xargs -r kill -9
		ip netns del "f12-$host"
	done
	ip link del f12-lan
	rm -rf "$work"
} 2>/dev/null
trap clean EXIT
pass() { echo "ok    $*"; }
wrong() {
	echo "FAIL  $*"
	tail -n 8 "$work"/*/log | cut -c1-300
	exit 1
}

# Stands in for systemd, for the two services that share.sh starts and stops.
cat >"$work/systemctl" <<'FAKE'
#!/bin/bash
case "$*" in
disable*keepalived | restart*) [ ! -f "$HOST_DIR/${*: -1}.pid" ] || { kill "$(cat "$HOST_DIR/${*: -1}.pid")" && sleep 1; } ;;
esac
case "$*" in
"restart f12") (set -a && . /etc/f12/f12.env && exec setsid /opt/f12/current/bin/f12-launcher run) >>"$HOST_DIR/log" 2>&1 & ;;
"restart keepalived") setsid keepalived -n -l -p "$HOST_DIR/k.pid" -r "$HOST_DIR/v.pid" -c "$HOST_DIR/c.pid" >>"$HOST_DIR/log" 2>&1 & ;;
*) exit 0 ;;
esac
echo $! >"$HOST_DIR/${*: -1}.pid"
FAKE
chmod 755 "$work/systemctl"

on() { # HOST COMMAND...: runs it on that host
	local host=$1
	shift
	# shellcheck disable=SC2016 # the shell of that host fills these in
	ip netns exec "f12-$host" env HOST_DIR="$work/$host" PATH="$work:$PATH" unshare -m bash -c '
		mount --bind "$HOST_DIR/opt" /opt && mkdir -p /etc/keepalived && mount --bind "$HOST_DIR/etc" /etc/f12 &&
		mount --bind "$HOST_DIR/keepalived" /etc/keepalived && exec "$@"' on "$@"
}
has() { [[ $(ip netns exec "f12-$1" ip -o addr) == *" $shared/32 "* ]]; }
within() { # SECONDS WHAT COMMAND...
	local limit=$1 what=$2 start=$SECONDS
	shift 2
	until "$@"; do
		[ $((SECONDS - start)) -lt "$limit" ] || wrong "$what"
		sleep 0.2
	done
	pass "$what, after $((SECONDS - start)) s"
}
api() { on a curl -fsSk -b "$work/cookie" -c "$work/cookie" -H 'Content-Type: application/json' -X "$1" "https://127.0.0.1:8181/api/v1/$2" ${3:+-d "$3"}; }
other_is() { api GET hosts | python3 -c 'import json, sys
h = json.load(sys.stdin)["hosts"]
sys.exit(not (len(h) == 2 and h[1]["online"] and h[1]["state"] == "current" and h[1]["shared"]["here"] == (sys.argv[1] == "active")))' "$1" 2>/dev/null; }
visit() { # constant requests, each over a new connection
	(while :; do echo "$(date +%s.%N) $(curl -s -m 1 -o /dev/null -w '%{http_code}' "http://$shared:8080/")" && sleep 0.1; done >"$work/visits") &
	loop=$!
}
failures() {
	sleep 1
	if kill "$loop"; then wait "$loop" 2>/dev/null || true; fi
	loop=''
	awk '$2 == "000" { n++; if (!first) first = $1; last = $1 } END { printf "%d of %d requests failed, over %.1f s\n", n, NR, last - first }' "$work/visits"
}
none_failed() { [[ $1 == 0\ * ]] || wrong "$2: $1" && pass "$2: $1"; }

mkdir -p /etc/f12 /etc/keepalived
ip link add f12-lan type bridge && ip addr add 198.51.100.1/24 dev f12-lan && ip link set f12-lan up
number=11
for host in a b; do
	mkdir -p "$work/$host"/{opt/f12/current,etc,keepalived,data,run}
	find /etc/keepalived -maxdepth 1 -type f ! -name keepalived.conf -exec cp -t "$work/$host/keepalived" {} + # it reads its build options there
	tar -xzf "$package" -C "$work/$host/opt/f12/current" --no-same-owner
	ip netns add "f12-$host" && ip link add "f12-$host" type veth peer name eth0 netns "f12-$host"
	ip link set "f12-$host" master f12-lan up
	ip -n "f12-$host" link set lo up && ip -n "f12-$host" link set eth0 up
	ip -n "f12-$host" addr add "198.51.100.$number/24" dev eth0 && ip -n "f12-$host" route add default via 198.51.100.1
	root=/opt/f12/current mode=aio
	[ "$host" = a ] || mode=data-plane
	printf '%s\n' "F12_MODE=$mode" "F12_DATA=$work/$host/data" "F12_RUN=$work/$host/run" "F12_BINARY=$root/lib/f12" "F12_ENVOY=$root/bin/envoy" \
		"F12_MODULES=$root/modules" "F12_RULES=$root/crs" "F12_JOIN_CODE_FILE=$work/b/code" >"$work/$host/etc/f12.env"
	number=$((number + 1))
done

on a /opt/f12/current/share.sh "$shared"
within 30 "the first host has the address" has a
within 30 "F12 there is ready" grep -q 'code=' "$work/a/log"
code=$(sed -n 's/.*code=//p' "$work/a/log" | tail -1 | tr -d '"')
api POST setup "{\"token\":\"$code\",\"name\":\"admin\",\"password\":\"only for this test 1\",\"view\":\"quick\"}" >/dev/null
api POST hosts '{"name":"b","group":"default","address":"198.51.100.11"}' | python3 -c 'import json, sys; print(json.load(sys.stdin)["code"])' >"$work/b/code"
on b /opt/f12/current/share.sh "$shared"
within 40 "the second host joined and waits" other_is waiting

visit
api PUT hosts/local/standby '{"on":true}'
within 15 "standby moves the address" other_is active
if has a; then wrong "both have the address"; fi
api PUT hosts/local/standby '{"on":false}'
sleep 6
has b || wrong "the address went back by itself"
none_failed "$(failures)" "standby and back"

visit
kill "$(cat "$work/b/f12.pid")" # an orderly stop, as before an update
within 20 "an orderly stop moves the address" has a
none_failed "$(failures)" "orderly stop"

on b systemctl restart f12
within 30 "the second host is back" other_is waiting
visit
ip netns pids f12-a | xargs -r kill -9 # the whole machine fails
within 15 "a crash moves the address" has b
sleep 1
echo "ok    crash: $(failures)"
