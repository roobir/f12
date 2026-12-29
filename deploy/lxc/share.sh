#!/bin/bash
# Lets this F12 host share one address with another one in the same network:
#   share.sh ADDRESS   the other host gets the same command with the same address
#   share.sh off       only its own address again
# Keepalived gives the address to one of them, and to the other one when F12 there stops, fails or is on
# standby. Both need the same version of this file. f12-lxc.sh runs it inside the container.
set -euo pipefail
export LC_ALL=C # Proxmox passes on its own language, which this container may not have
settings=/etc/f12/f12.env
config=/etc/keepalived/keepalived.conf

fail() {
	echo "f12: $*" >&2
	exit 1
}

# set_in_settings NAME [VALUE]: without a value, the setting goes.
set_in_settings() {
	sed -i "/^$1=/d" "$settings"
	[ $# -lt 2 ] || echo "$1=$2" >>"$settings"
}

[ "$(id -u)" = 0 ] || fail "run this as root"
[ -f "$settings" ] || fail "install F12 first"
if [ "${1:-}" = off ]; then
	systemctl disable --quiet --now keepalived 2>/dev/null || true
	rm -f "$config"
	set_in_settings F12_SHARED_ADDRESS
	set_in_settings F12_STOP_DELAY
	systemctl restart f12
	echo "This host no longer shares an address."
	exit 0
fi

address=${1:-}
[[ $address =~ ^([0-9]{1,3}\.){3}([0-9]{1,3})$ ]] || fail "give the shared IPv4 address, without a prefix"
number=${BASH_REMATCH[2]}
if [ "$number" -lt 1 ] || [ "$number" -gt 254 ]; then fail "$address is not an address of a host"; fi
grep -qx F12_MODE=control-plane "$settings" && fail "a control host carries no traffic, so it has no address to share"
interface=$(ip -o route show default | awk '{ for (i = 1; i < NF; i++) if ($i == "dev") { print $(i + 1); exit } }')
[ -n "$interface" ] || fail "this host has no default route, so it is not clear which network is meant"
own=$(ip -o -4 addr show dev "$interface" | awk '{ sub("/.*", "", $4); print $4; exit }')
[ "$address" != "$own" ] || fail "$address is this host's own address; choose a free one"
if ! command -v keepalived >/dev/null; then
	export DEBIAN_FRONTEND=noninteractive
	apt-get update -qq && apt-get install -y -qq --no-install-recommends keepalived >/dev/null
fi

# The priority is the same on both, so the address stays where it is until something changes. A failed check only
# lowers it: if both have a problem, one still answers. The router ID has to be unique in a network.
install -d -m 0755 /etc/keepalived
cat >"$config" <<TEXT
# Written by F12's share.sh, which replaces it.
global_defs {
    enable_script_security
    script_user nobody
}
vrrp_script f12 {
    script "/opt/f12/current/check-health"
    interval 1
    timeout 2
    fall 2
    rise 3
    weight -50
}
vrrp_instance f12 {
    state BACKUP
    interface $interface
    virtual_router_id $number
    priority 100
    advert_int 1
    garp_master_refresh 60
    virtual_ipaddress {
        $address/32
    }
    track_script {
        f12
    }
}
TEXT
set_in_settings F12_SHARED_ADDRESS "$address"
set_in_settings F12_STOP_DELAY 8s # keep serving until the other host has the address
systemctl restart f12
systemctl enable --quiet keepalived
systemctl restart keepalived
echo "This host shares $address."
