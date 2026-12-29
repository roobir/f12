#!/bin/bash
# Tests deploy/lxc on this machine: test/lxc/run.sh PACKAGE KEYTOOL
#   PACKAGE  f12_linux_ARCH.tar.gz from scripts/release.sh
#   KEYTOOL  a built cmd/f12-release
# Run it as root on a machine to throw away, with systemd and nftables: it installs and removes F12.
set -euo pipefail
cd "$(dirname "$0")/../.."
package=$(realpath "$1") keytool=$(realpath "$2")
FAKE=$(mktemp -d)
export FAKE PATH="$FAKE/bin:$PATH"
if [ -e /opt/f12 ] || [ -e /var/lib/f12 ]; then echo "F12 is installed here already" >&2; exit 1; fi

clean() {
	systemctl disable --quiet --now f12 f12-ports f12-base.socket f12-base f12-base-nightly.timer 2>/dev/null || true
	rm -rf /opt/f12 /etc/f12 /var/lib/f12 /var/lib/f12-base /usr/local/bin/f12 /etc/systemd/system/f12.service /etc/systemd/system/f12-ports.service /etc/systemd/system/f12-base*
	systemctl daemon-reload
	userdel f12 2>/dev/null || true
}
trap 'clean; rm -rf "$FAKE"' EXIT
pass() { echo "ok    $*"; }
wrong() {
	echo "FAIL  $*"
	exit 1
}
refused() { # TEXT COMMAND...: the command must fail and say why
	local text=$1 out
	shift
	if out=$("$@" 2>&1); then wrong "accepted: $text"; fi
	grep -qF "$text" <<<"$out" || wrong "expected \"$text\", got: $out"
	pass "refused: $text"
}
sign() {
	"$keytool" sign -key "$FAKE/key" -dir "$FAKE/release" -version "$(cat VERSION)" -engine "$(cat ENGINE)" -changelog "$FAKE/notes"
}

mkdir -p "$FAKE/bin" "$FAKE/release"
for name in pct pvesh pveam pvesm qm vzdump ip curl; do install -m 0755 test/lxc/proxmox.sh "$FAKE/bin/$name"; done
real_curl=$(PATH=${PATH#*:} command -v curl)
"$keytool" keygen -key "$FAKE/key" >"$FAKE/key.pub"
echo notes >"$FAKE/notes"
file=$(basename "$package")
cp "$package" "$FAKE/release/$file"
tar -xOf "$package" lib/f12 >"$FAKE/release/f12-linux-$(dpkg --print-architecture)"
sign
script=$FAKE/f12-lxc.sh # with a throw-away key in the second place
sed "s|\"2zn+.*\"|\"$(cat "$FAKE/key.pub")\"|" deploy/lxc/f12-lxc.sh >"$script"

refused "signature of this release is wrong" bash deploy/lxc/f12-lxc.sh --yes # the real keys
echo x >>"$FAKE/release/$file"
refused "checksum of $file is wrong" bash "$script" --yes
cp "$package" "$FAKE/release/$file"
refused "not version 9.9.9" bash "$script" --yes --version 9.9.9
refused "needs a join code" bash "$script" --yes --role proxy
refused "no \"vmbr7\" here; choose one of: vmbr0, vmbr1" bash "$script" --yes --bridge vmbr7
refused "between 1 and 4094" bash "$script" --yes --vlan 5000
refused "no \"tank\" here; choose one of: local, fast" bash "$script" --yes --storage tank
refused "an IPv4 address without a prefix" bash "$script" --yes --shared 192.0.2.20/24
refused "is not a number" bash "$script" --yes --memory 2G
refused "there is no file /nowhere" bash "$script" --package /nowhere
refused "no terminal for the menus" setsid bash "$script"
refused "needs a gateway" bash "$script" --yes --ip 192.0.2.10/24
refused "need a fixed address" bash "$script" --yes --dns 192.0.2.53
refused "one to three DNS servers" bash "$script" --yes --ip 192.0.2.10/24 --gateway 192.0.2.1 --dns "192.0.2.1 192.0.2.2 192.0.2.3 192.0.2.4"
if grep -q '^pct create' "$FAKE/calls"; then wrong "a refused run created a container"; fi

out=$(bash "$script" --yes)
grep -q "Setup code: ." <<<"$out" || wrong "no setup code in: $out"
grep -q '^pct create 120 local:vztmpl/debian-13-standard_13.10-1_amd64.tar.zst .*--unprivileged 1 .*bridge=vmbr1,ip=dhcp --onboot' "$FAKE/calls" || wrong "$(grep '^pct create' "$FAKE/calls")"
pass "all in one container, from a signed release"
"$real_curl" -fsSk -o /dev/null https://127.0.0.1:8181/ || wrong "no administration page"
[ "$("$real_curl" -s -o /dev/null -w '%{http_code}' http://127.0.0.1/)" != 000 ] || wrong "nothing answers on port 80"
"$real_curl" -sk -o /dev/null https://127.0.0.1/ || [ $? = 35 ] || wrong "nothing answers on port 443" # 35: no certificate yet
address=$(hostname -I | cut -d ' ' -f 1)
ip netns add f12-visitor && ip link add f12-a type veth peer name f12-b netns f12-visitor
trap 'ip netns del f12-visitor; clean; rm -rf "$FAKE"' EXIT
ip addr add 198.51.100.1/24 dev f12-a && ip link set f12-a up
ip -n f12-visitor addr add 198.51.100.2/24 dev f12-b && ip -n f12-visitor link set f12-b up && ip -n f12-visitor route add default via 198.51.100.1
[ "$(ip netns exec f12-visitor "$real_curl" -s -o /dev/null -w '%{http_code}' "http://$address/")" != 000 ] || wrong "port 80 is closed for others"
pass "ports 80 and 443 answer here and from another machine"
[ "$(ps -o user= -C envoy | sort -u)" = f12 ] || wrong "Envoy runs as $(ps -o user= -C envoy)"
[ "$(awk '/CapEff/ { print $2 }' "/proc/$(pgrep -x envoy | head -1)/status")" = 0000000000000000 ] || wrong "Envoy has rights"
[ "$(f12 version | head -1 | grep -c "$(cat VERSION)")" = 1 ] || wrong "f12 version says $(f12 version)"
pass "no rights, and the f12 command works"
as_f12() { setpriv --reuid "$1" --regid "$1" --clear-groups "$real_curl" -fsS --unix-socket /run/f12-base.sock "http://base/$2" 2>&1; }
grep -q '"automatic":true' <<<"$(as_f12 f12 status)" || wrong "the helper of the system says $(as_f12 f12 status)"
if as_f12 nobody status >/dev/null; then wrong "everybody can use the helper of the system"; fi
if nsenter -t "$(pgrep -x envoy | head -1)" -m setpriv --reuid f12 --regid f12 --clear-groups /bin/sh -c true 2>/dev/null; then wrong "F12 can start a shell"; fi
pass "only F12 can ask for updates of the system, and it cannot start a shell"

# Stands in for Keepalived, and writes down which version it finds when it is reloaded.
printf '%s\n' '[Service]' 'ExecStart=/bin/sleep infinity' "ExecReload=/bin/sh -c 'readlink /opt/f12/current >/run/f12-reloaded'" >/etc/systemd/system/keepalived.service
systemctl daemon-reload && systemctl restart keepalived

key=$(sha256sum /var/lib/f12/secrets.key)
systemctl restart f12-ports f12
bash "$script" update 120 --version "$(cat VERSION)" >/dev/null
[ "$key" = "$(sha256sum /var/lib/f12/secrets.key)" ] || wrong "the update lost the data"
[ "$(find /opt/f12 -mindepth 1 -maxdepth 1 -type d | wc -l)" = 1 ] || wrong "the same package was stored twice"
pass "updating to the same version changes nothing"
[ "$(cat /run/f12-reloaded 2>/dev/null)" = "$(readlink /opt/f12/current)" ] || wrong "Keepalived still asks the version before the update"
pass "Keepalived asks the new version after an update"

# Refresh: what it calls on Proxmox, and that it goes back when a site is lost.
printf '200 a.test\n502 b.test\n403 c.test\n' >"$FAKE/sites-before"
printf '302 a.test\n000 b.test\n403 c.test\n' >"$FAKE/sites-after"
: >"$FAKE/calls"
out=$(bash "$script" refresh 120 --yes)
grep -q "3 site names were compared, and none was lost" <<<"$out" || wrong "refresh says: $out"
steps=$(grep -oE '^pct (snapshot|reboot|rollback) 120|harden.sh$|automatic-on$' "$FAKE/calls" | tr '\n' ' ')
[ "$steps" = "pct snapshot 120 harden.sh pct reboot 120 " ] || wrong "refresh did: $steps"
pass "refresh: snapshot, update, harden, restart; a site that was down before does not count"
printf '200 a.test\n502 b.test\n503 c.test\n' >"$FAKE/sites-after"
sed 's/seq 30); do$/seq 2); do/' "$script" >"$FAKE/short.sh" # do not wait so long for it
: >"$FAKE/calls"
refused "does not answer any more: c.test" bash "$FAKE/short.sh" refresh 120 --yes
grep -q '^pct rollback 120 before-refresh-' "$FAKE/calls" || wrong "refresh did not go back"
pass "refresh goes back to the snapshot when a site is lost"
touch "$FAKE/no-snapshots" "$FAKE/no-backups" && : >"$FAKE/calls"
refused "the backup did not work, so nothing was changed" bash "$script" refresh 120 --yes
if grep -qE 'install.sh|harden.sh|rollback|restore' "$FAKE/calls"; then wrong "refresh changed something without a way back"; fi
refused 'no "tank" here' bash "$script" refresh 120 --yes --backup-storage tank
rm "$FAKE/no-backups" && : >"$FAKE/calls"
refused "does not answer any more: c.test" bash "$FAKE/short.sh" refresh 120 --yes
grep -q '^pct restore 120 local:backup/vzdump-lxc-120-2026_12_29-00_00_00.tar.zst --storage fast --force 1' "$FAKE/calls" || wrong "refresh did not go back to its backup"
rm "$FAKE/backup"
cp "$FAKE/sites-before" "$FAKE/sites-after"
out=$(bash "$script" refresh 120 --yes)
grep -q "pvesm free local:backup/vzdump-lxc-120-2026_12_29" <<<"$out" || wrong "refresh with a backup says: $out"
pass "refresh makes a backup where a snapshot is not possible, and goes back to it"
rm "$FAKE/backup" && : >"$FAKE/calls"
bash "$script" refresh 120 --yes --without-backup >/dev/null || wrong "refresh without a way back"
if grep -qE '^(vzdump|pct snapshot)' "$FAKE/calls"; then wrong "refresh made a way back that nobody wanted"; fi
rm "$FAKE/no-snapshots"
pass "refresh without a way back only when asked for"

systemctl stop keepalived && rm /etc/systemd/system/keepalived.service /run/f12-reloaded && systemctl daemon-reload

mkdir "$FAKE/next" && tar -xzf "$package" -C "$FAKE/next"
echo 99.0.0 >"$FAKE/next/VERSION" && printf '#!/bin/sh\nexit 1\n' >"$FAKE/next/lib/f12"
sed 's/seq 90/seq 15/' -i "$FAKE/next/install.sh" # do not wait so long for it
pack() { tar -cf - -C "$FAKE/next" . | gzip -1 >"$1"; }
pack "$FAKE/broken.tar.gz"
refused "the version before it is back" bash "$script" update 120 --package "$FAKE/broken.tar.gz"
"$real_curl" -fsSk -o /dev/null https://127.0.0.1:8181/ || wrong "F12 is not back"
echo 0.0.1 >"$FAKE/next/VERSION" && pack "$FAKE/old.tar.gz"
refused "0.0.1 is older" bash "$script" update 120 --package "$FAKE/old.tar.gz"

clean
printf 'search lab.example\nnameserver 192.0.2.53\n' >"$FAKE/resolv.conf"
RESOLV_CONF=$FAKE/resolv.conf bash "$script" --yes --role control --package "$package" --ip 192.0.2.10/24 --gateway 192.0.2.1 --search-domain none >/dev/null
grep -q '^pct create .*ip=192.0.2.10/24,gw=192.0.2.1 --nameserver 192.0.2.53 --searchdomain invalid --onboot' "$FAKE/calls" || wrong "$(grep '^pct create' "$FAKE/calls" | tail -1)"
pass "a fixed address with the DNS server of the host, and no search domain"
grep -qx F12_MODE=control-plane /etc/f12/f12.env || wrong "not a control host"
if pgrep -x envoy >/dev/null; then wrong "a control host runs Envoy"; fi
pass "control host"
refused "has no address to share" bash "$script" share 120 192.0.2.20
