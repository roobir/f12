#!/bin/sh
# Installs or updates F12 on this Debian 13 machine from the unpacked package this file is in:
#   install.sh [aio|control-plane|data-plane]
# f12-lxc.sh runs it inside a new LXC container. The role only counts the first time. A version
# that does not start is replaced by the one before it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=/opt/f12
settings=/etc/f12/f12.env
join_code=/etc/f12/join-code

fail() {
	echo "f12: $*" >&2
	exit 1
}

# activate makes one unpacked version the running one.
activate() {
	ln -sfn "$1" "$root/current"
	install -m 0644 "$1/f12.service" "$1/f12-ports.service" /etc/systemd/system/
	install -m 0755 "$1/f12" /usr/local/bin/f12
	if [ -f "$1/f12-base.socket" ]; then
		install -m 0644 "$1"/f12-base* /etc/systemd/system/
	else # a version before 0.1.5 has no helper for the system
		systemctl disable --quiet --now f12-base.socket f12-base-nightly.timer 2>/dev/null || true
		rm -f /etc/systemd/system/f12-base*
	fi
	systemctl daemon-reload
	systemctl enable --quiet f12-ports f12
	systemctl restart f12-ports f12
	if [ -f "$1/f12-base.socket" ]; then
		systemctl enable --quiet --now f12-base.socket f12-base-nightly.timer
		systemctl try-restart --no-block f12-base # waits for an update of the system that is still running
	fi
}

healthy() (
	set -a
	# shellcheck source=/dev/null
	. "$settings"
	setpriv --reuid f12 --regid f12 --init-groups "$root/current/bin/f12-launcher" health >/dev/null 2>&1
)

starts() {
	for _ in $(seq 90); do
		if healthy; then
			# Keepalived keeps asking the version it started with, whose folder a later update removes.
			! systemctl is-active --quiet keepalived || systemctl reload keepalived
			return 0
		fi
		sleep 1
	done
	return 1
}

[ "$(id -u)" = 0 ] || fail "run this as root"
[ -d /run/systemd/system ] || fail "this needs a machine with systemd"
command -v nft >/dev/null || fail "install nftables first"
"$here/bin/envoy" --version >/dev/null 2>&1 || fail "Envoy does not run here; use Debian 13 on the same processor type"

version=$(cat "$here/VERSION")
previous=$(readlink "$root/current" 2>/dev/null || true)
if [ -n "$previous" ]; then
	newest=$(printf '%s\n%s\n' "$version" "$(cat "$previous/VERSION")" | sort -V | tail -1)
	[ "$newest" = "$version" ] || fail "F12 $newest is installed, and $version is older"
fi

if [ ! -f "$settings" ]; then
	role=${1:-aio}
	case $role in
	aio | control-plane) ;;
	data-plane) [ -s "$join_code" ] || fail "put the join code in $join_code first" ;;
	*) fail "unknown role $role" ;;
	esac
	id f12 >/dev/null 2>&1 || useradd --system --user-group --home-dir /var/lib/f12 --shell /usr/sbin/nologin f12
	install -d -m 0755 /etc/f12
	{
		echo "# Settings of F12; see docs/operation.md. Restart after a change: systemctl restart f12"
		echo "F12_MODE=$role"
		echo "F12_DATA=/var/lib/f12"
		echo "F12_RUN=/run/f12"
		echo "F12_BINARY=$root/current/lib/f12"
		echo "F12_ENVOY=$root/current/bin/envoy"
		echo "F12_MODULES=$root/current/modules"
		echo "F12_RULES=$root/current/crs"
		[ "$role" != data-plane ] || echo "F12_JOIN_CODE_FILE=$join_code"
	} >"$settings"
	[ ! -f "$join_code" ] || { chown root:f12 "$join_code" && chmod 0640 "$join_code"; }
fi

# Builds of the same version can differ while testing, so the directory also names the content.
target=$root/$version-$(cat "$here/lib/f12" "$here/bin/envoy" | sha256sum | cut -c1-12)
if [ "$here" != "$target" ]; then
	rm -rf "$target.new"
	mkdir -p "$target.new"
	cp -R "$here/." "$target.new/"
	chown -R root:root "$target.new"
	chmod -R u=rwX,go=rX "$target.new"
	if [ "$previous" = "$target" ]; then
		rm -rf "$target.new" # nothing new; only start it again
	else
		rm -rf "$target"
		mv "$target.new" "$target"
	fi
fi

activate "$target"
if ! starts; then
	journalctl -u f12 -n 20 --no-pager >&2 || true
	if [ -n "$previous" ] && [ "$previous" != "$target" ]; then
		activate "$previous"
		starts || fail "neither F12 $version nor the version before it starts"
		fail "F12 $version does not start, so the version before it is back"
	fi
	fail "F12 $version does not start; its log is above"
fi

# The version before this one stays as the way back; older ones go.
for old in "$root"/*-*; do
	[ "$old" = "$target" ] || [ "$old" = "$previous" ] || rm -rf "$old"
done
echo "F12 $version is running."
