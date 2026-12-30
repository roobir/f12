#!/bin/bash
# Tests the menus of deploy/lxc/f12-lxc.sh: test/lxc/menus.sh [SCRIPT]
# Each run answers the menus and cancels at the last question, so nothing is created. It needs python3,
# which gives the script a terminal, and bash 4.3 or later. It needs no root and no Proxmox.
set -euo pipefail
cd "$(dirname "$0")/../.."
script=$(realpath "${1:-deploy/lxc/f12-lxc.sh}")
FAKE=$(mktemp -d)
export FAKE PATH="$FAKE/bin:$PATH"
trap 'rm -rf "$FAKE"' EXIT
mkdir "$FAKE/bin"
for name in pct pvesh pveam pvesm qm ip; do install -m 0755 test/lxc/proxmox.sh "$FAKE/bin/$name"; done
printf '#!/bin/sh\necho 0\n' >"$FAKE/bin/id"
# Stands in for whiptail: writes down each window and gives the next answer, or cancels when none is left.
cat >"$FAKE/bin/whiptail" <<'WHIPTAIL'
#!/bin/bash
printf '%s\n' "$*" >>"$FAKE/screens"
read -r answer <"$FAKE/answers" || exit 1
sed 1d "$FAKE/answers" >"$FAKE/rest" && mv "$FAKE/rest" "$FAKE/answers"
printf '%s' "$answer" >&2
WHIPTAIL
chmod 755 "$FAKE/bin/id" "$FAKE/bin/whiptail"
export RESOLV_CONF=$FAKE/resolv.conf
printf 'search lab.example. # home\nnameserver 127.0.0.1\nnameserver 192.0.2.53\n' >"$RESOLV_CONF"

local_package=$script # without it, the script asks which version is the latest
wrong() {
	echo "FAIL  $*"
	cat "$FAKE/screens" "$FAKE/out"
	exit 1
}
# menus "OPTIONS" ANSWER...: goes through the menus. Storage, templates and bridge are asked every time.
menus() {
	local -a options from=()
	[ -z "$local_package" ] || from=(--package "$local_package")
	read -r -a options <<<"$1"
	shift
	: >"$FAKE/screens"
	printf '%s\n' "$@" >"$FAKE/answers"
	if python3 -c 'import os, pty, sys; sys.exit(os.WEXITSTATUS(pty.spawn(sys.argv[1:])))' \
		bash "$script" ${from[@]+"${from[@]}"} ${options[@]+"${options[@]}"} >"$FAKE/out" </dev/null; then wrong "it was not cancelled"; fi
	grep -q "nothing was changed" "$FAKE/out" || wrong "no reason given"
	if grep -q '^pct create' "$FAKE/calls"; then wrong "a container was created"; fi
}
shows() { grep -qF -- "$1" "$FAKE/screens" || wrong "expected \"$1\""; }
hides() { if grep -qF -- "$1" "$FAKE/screens"; then wrong "did not expect \"$1\""; fi; }

menus "" solo quick local local vmbr1
shows "Create this container?"
shows "Runs       everything: settings and traffic"
shows "Shared     none"
hides "Shared address of the pair"
echo "ok    one container is not asked for a shared address"

menus "" first quick local local vmbr1 "" none 192.0.2.20
[ "$(grep -c 'a pair needs an address' "$FAKE/screens")" = 2 ] || wrong "a pair without an address"
shows "Runs       everything: settings and traffic"
shows "Shared     192.0.2.20, with the other container of the pair"
echo "ok    the first of a pair needs a shared address"

menus "" first own 120 f12 2 2048 8 local local vmbr1 none fixed 192.0.2.10/24 192.0.2.1 192.0.2.53 lab.example 192.0.2.10 192.0.2.1 192.0.2.20
[ "$(grep -c 'of this container or of the gateway' "$FAKE/screens")" = 2 ] || wrong "an address that is taken"
shows "Address    192.0.2.10/24 through 192.0.2.1"
echo "ok    the shared address is another one than those of the container and the gateway"

menus "" solo own 120 f12 2 2048 8 local local vmbr1 none fixed 192.0.2.10/24 192.0.2.1 127.0.0.1 "" 192.0.2.300x "192.0.2.53, 2001:db8::53" none
shows "because F12 may use any of them. 16 70 192.0.2.53"
shows "Search domain, or none 16 70 lab.example"
shows "127.0.0.1 would be the container itself"
shows "enter one to three DNS servers"
shows '"192.0.2.300x" is not the address of a DNS server'
shows "DNS        192.0.2.53 2001:db8::53 (search domain: none)"
menus "--ip 192.0.2.10/24 --gateway 192.0.2.1" solo quick local local vmbr1 192.0.2.53
hides "Search domain, or none"
shows "DNS        192.0.2.53 (search domain: lab.example)"
menus "" solo own 120 f12 2 2048 8 local local vmbr1 none dhcp
hides "DNS servers"
shows "DNS        from DHCP"
echo "ok    DNS servers are asked with a fixed address, and start with those of the host"

menus "" second quick local local vmbr1 192.0.2.20 f12join_test
shows "Enter the same one as for the first container"
shows "Join code"
shows "Runs       traffic only, joins a control host"
echo "ok    the second of a pair needs the address and a join code"

menus "" proxy quick local local vmbr1 f12join_test
hides "Shared address of the pair"
menus "" control quick local local vmbr1
shows "Runs       settings only, no traffic"
hides "Shared address of the pair"
menus "--role aio --shared 192.0.2.20" quick local local vmbr1
hides "What do you want to set up?"
shows "Shared     192.0.2.20"
echo "ok    extra proxy, settings only, and options instead of menus"

cat >"$FAKE/bin/pct" <<'PCT'
#!/bin/sh
echo "pct $*" >>"$FAKE/calls"
case $* in
list) printf 'VMID Status Lock Name\n120 running f12\n121 running files\n122 stopped f12-old\n123 running f12-b\n' ;;
"config 121") echo "description: files" ;;
config*) echo "description: F12 reverse proxy (aio). Administration%3A port 8181" ;;
exec*sed*) echo data-plane ;;
esac
PCT
menus "" refresh 123
shows "Bring an F12 container that you have up to date"
shows "Which container? 10 76 2 120"
hides "files"
shows "Refresh container 123?"
shows "refresh its control host first"
if grep -qE '^pct (snapshot|push|reboot)' "$FAKE/calls"; then wrong "a cancelled refresh did something"; fi
echo "ok    refresh offers only running containers with F12, and asks first"

# From here on, the containers say which F12 they have, and the latest one is 0.1.7. 120 is older, 123 was updated in F12
# but never hardened, and 124 is like a new one.
cat >"$FAKE/bin/pct" <<'PCT'
#!/bin/sh
echo "pct $*" >>"$FAKE/calls"
case $* in
list) printf 'VMID Status Lock Name\n120 running f12\n121 running files\n123 running f12-b\n124 running f12-c\n' | grep -vE "$(cat "$FAKE/gone")" ;;
"config 121") echo "description: files" ;;
config*) echo "description: F12 reverse proxy (aio). Administration%3A port 8181" ;;
status*) exit 1 ;; # the ID is free
"exec 120 "*VERSION) echo 0.1.4 ;;
exec*VERSION) echo 0.1.7 ;;
"exec 124 "*90f12) ;;
exec*90f12) exit 1 ;;
esac
PCT
cat >"$FAKE/bin/curl" <<'CURL'
#!/bin/sh
[ ! -e "$FAKE/offline" ] || exit 6
printf '# F12 0.1.7\nabc  file\n'
CURL
chmod 755 "$FAKE/bin/curl"
echo nothing >"$FAKE/gone"
local_package=''
menus "" 123
shows "Refresh 120  has 0.1.4, not 0.1.7, and more programs than it needs"
shows "Refresh 123  more programs than it needs"
hides "Refresh 124"
shows "--default-item 120"
shows "Refresh container 123?"
hides "What do you want to set up?"
menus "" new solo quick local local vmbr1
shows "Create this container?"
menus "--version 0.1.4" 123
shows "Refresh 120  more programs than it needs"
touch "$FAKE/offline"
menus "" 120
shows "Refresh 120  more programs than it needs"
rm "$FAKE/offline"
echo "ok    older containers are offered first, for each of the two reasons"

echo '^12[03]' >"$FAKE/gone"
menus "" solo quick local local vmbr1
hides "Refresh 124"
shows "Bring an F12 container that you have up to date"
menus "--role aio" quick local local vmbr1
hides "as a new container would be"
echo "ok    nothing is offered if all containers are like new ones, or if options say what to do"
