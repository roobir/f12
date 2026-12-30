#!/usr/bin/env bash
# size-exception: one file, because people download and read just this one.
#
# F12 in an LXC container on Proxmox VE 8.4 or later. Run it as root on the Proxmox host:
#   bash f12-lxc.sh              shows a few menus, creates a container and installs F12 in it. If this host has an
#                                older F12 container, it offers to refresh that one first
#   bash f12-lxc.sh update ID    installs the latest release in a container made by this script
#   bash f12-lxc.sh refresh ID   the same, and leaves only what F12 needs in the container; goes back if a site stops
#   bash f12-lxc.sh share ID ADDRESS   lets two F12 containers share one address
#   bash f12-lxc.sh harden ID    removes everything that F12 does not need from an older container
#   bash f12-lxc.sh --help       all options, to run it without questions
#
# The container is unprivileged, runs Debian 13 and has no Docker in it. Nothing is installed on
# the Proxmox host. The F12 package is only used if its signature fits one of the keys below.
set -euo pipefail

# The same as deploy/release-keys.txt; a test compares them.
KEYS=(
	"6y7sFoAbY6zhJUfwneTWltYWaVMlXfUvBkXXXAtU3+A="
	"2zn+R9Gf2Kr9t+OHa2BdO8FETmvlXg59r5mLCGQkgzM="
)
RELEASES=https://github.com/roobir/f12/releases
RESOLV_CONF=${RESOLV_CONF:-/etc/resolv.conf} # another file in the tests

action=create ctid='' name='' role='' cores='' memory='' disk='' storage='' templates='' bridge='' vlan=''
ip='' gateway='' dns='' search='' version='' package='' code_file='' shared='' pair='' ask=yes containers=() style='' reply='' created='' way_back=yes undo='' restore_to='' backup_storage=''
work=$(mktemp -d)

usage() {
	cat <<-'TEXT'
		Usage: bash f12-lxc.sh [create] [options]
		       bash f12-lxc.sh update ID [--version X.Y.Z | --package FILE]
		       bash f12-lxc.sh refresh ID [--version X.Y.Z | --package FILE] [--backup-storage NAME] [--yes]
		       bash f12-lxc.sh share ID ADDRESS|off
		       bash f12-lxc.sh harden ID

		  --role ROLE          aio: settings and traffic in one container (default)
		                       control: settings and administration, for proxies elsewhere
		                       proxy: only traffic; joins a control host with a code
		  --join-code-file F   for a proxy: file with the code from Hosts > Add host (otherwise it asks)
		  --id ID              container ID (default: the next free one)
		  --name NAME          host name (default: f12)
		  --cores N            default 2
		  --memory MB          default 2048
		  --disk GB            default 8
		  --storage NAME       where the disk goes (default: the first that can hold containers)
		  --templates NAME     where the Debian template goes (default: the first that can)
		  --bridge NAME        default: the one the Proxmox host itself uses
		  --vlan N             VLAN tag (default: none)
		  --ip ADDRESS/PREFIX  fixed address, such as 192.0.2.10/24 (default: DHCP)
		  --gateway ADDRESS    needed with --ip
		  --dns "ADDRESS ..."  up to three DNS servers, with --ip (default: those of the Proxmox host)
		  --search-domain NAME with --ip; or none (default: the one of the Proxmox host)
		  --shared ADDRESS     a free address that this container shares with a second one;
		                       whichever works has it (default: none)
		  --version X.Y.Z      another release than the latest
		  --package FILE       an F12 package that you built yourself; its signature is not checked
		  --backup-storage N   for refresh, where the container cannot have a snapshot (default: the first one)
		  --without-backup     refresh without a snapshot or a backup, so without a way back
		  --yes                no menus; use the defaults for everything not given
	TEXT
}

say() { printf '\033[1m==>\033[0m %s\n' "$*"; }
fail() {
	printf 'f12-lxc: %s\n' "$*" >&2
	exit 1
}

finish() {
	local result=$?
	set +e # everything below has to be tried
	rm -rf "$work"
	[ "$result" = 0 ] || [ -z "$undo" ] || go_back
	if [ "$result" != 0 ] && [ -n "$created" ]; then
		printf 'Container %s is still there, so you can look at it: pct enter %s\n' "$created" "$created" >&2
		printf 'To remove it with everything in it: pct stop %s; pct destroy %s\n' "$created" "$created" >&2
	fi
}
trap finish EXIT

# dialog shows one whiptail window and puts the answer in reply.
dialog() {
	reply=$(whiptail --title "F12 on Proxmox" "$@" 3>&1 1>&2 2>&3 </dev/tty) || fail "cancelled; nothing was changed"
}

# question VARIABLE TEXT DEFAULT CHECK: asks for what no option has set, until CHECK accepts it. A
# check prints what is wrong.
question() {
	local -n target=$1
	local problem=''
	if [ -n "$target" ] || [ "$ask" = no ]; then
		target=${target:-$3}
		problem=$("$4" "$target") || fail "$problem"
		return
	fi
	target=$3
	while :; do
		dialog --inputbox "${problem:+Not possible: $problem\n\n}$2" 16 70 "$target"
		target=$reply
		problem=$("$4" "$target") && return
	done
}

# pick VARIABLE TEXT DEFAULT NAME ABOUT [NAME ABOUT...]: a menu, unless there is only one choice.
pick() {
	local -n target=$1
	local text=$2 usual=$3 names='' i
	shift 3
	[ $# -gt 0 ] || fail "nothing found for \"$text\""
	for ((i = 1; i <= $#; i += 2)); do names+="${names:+, }${!i}"; done
	if [ -z "$target" ] && [ "$ask" = yes ] && [ $# -gt 2 ]; then
		dialog --notags --default-item "$usual" --menu "$text" $(($# / 2 + 8)) 76 $(($# / 2)) "$@"
		target=$reply
	fi
	target=${target:-$usual}
	[[ ", $names, " == *", $target, "* ]] || fail "there is no \"$target\" here; choose one of: $names"
}

# detail runs a question that only people who want to choose everything themselves see.
detail() {
	local before=$ask
	[ "$style" = own ] || ask=no
	"$@"
	ask=$before
}

number() { [[ $1 =~ ^[1-9][0-9]{0,8}$ ]] || { echo "\"$1\" is not a number" && return 1; }; }
free_id() {
	number "$1" || return 1
	if pct status "$1" >/dev/null 2>&1 || qm status "$1" >/dev/null 2>&1; then echo "ID $1 is taken" && return 1; fi
}
host_name() { [[ $1 =~ ^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$ ]] || { echo "\"$1\" is not a host name" && return 1; }; }
vlan_tag() { [ "$1" = none ] || { number "$1" >/dev/null && [ "$1" -le 4094 ]; } || { echo "a VLAN tag is between 1 and 4094, or none" && return 1; }; }
fixed_address() { [[ $1 == dhcp || $1 =~ ^[0-9a-fA-F.:]+/[0-9]+$ ]] || { echo "the address needs a prefix, such as 192.0.2.10/24" && return 1; }; }
shared_address() {
	if [ -n "$1" ] && { [ "$1" = "${ip%/*}" ] || [ "$1" = "$gateway" ]; }; then echo "$1 is the address of this container or of the gateway; choose a free one" && return 1; fi
	[[ $1 == none || $1 == off || $1 =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ ]] || { echo "the shared address is an IPv4 address without a prefix, such as 192.0.2.20, or none" && return 1; }
}
pair_address() {
	if [[ -z $1 || $1 == none || $1 == off ]]; then echo "a pair needs an address that both containers share" && return 1; fi
	shared_address "$1"
}
dns_servers() {
	local one
	local -a all
	read -ra all <<<"${1//,/ }"
	if [ ${#all[@]} = 0 ] || [ ${#all[@]} -gt 3 ]; then echo "enter one to three DNS servers (--dns)" && return 1; fi
	for one in "${all[@]}"; do
		[[ $one =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ || $one =~ ^[0-9a-fA-F]*:[0-9a-fA-F.:]+$ ]] || { echo "\"$one\" is not the address of a DNS server" && return 1; }
		[[ $one != 127.* && $one != ::1 ]] || { echo "$one would be the container itself; enter an address in the network" && return 1; }
	done
}
search_domains() { [[ $1 =~ ^[A-Za-z0-9]([A-Za-z0-9.\ -]*[A-Za-z0-9])?$ ]] || { echo "\"$1\" is not a domain; use a name such as example.com, or none" && return 1; }; }
plain_address() { [[ $1 =~ ^[0-9a-fA-F.:]+$ ]] || { echo "a fixed address needs a gateway (--gateway)" && return 1; }; }

read_options() {
	local problem
	case ${1:-} in
	create) shift ;;
	update)
		action=update ctid=${2:-}
		number "$ctid" || fail "update needs the ID of the container"
		shift 2
		;;
	share)
		action=share ctid=${2:-} shared=${3:-}
		number "$ctid" || fail "share needs the ID of the container"
		problem=$(shared_address "$shared") || fail "$problem"
		shift 3
		;;
	harden | refresh)
		action=$1 ctid=${2:-}
		number "$ctid" || fail "$1 needs the ID of the container"
		shift 2
		;;
	esac
	while [ $# -gt 0 ]; do
		case $1 in
		-h | --help) usage && exit 0 ;;
		--yes) ask=no && shift && continue ;;
		--without-backup) way_back=no && shift && continue ;;
		esac
		[ $# -gt 1 ] || fail "$1 is unknown or needs a value; see --help"
		case $1 in
		--role) role=$2 ;;
		--join-code-file) code_file=$2 ;;
		--id) ctid=$2 ;;
		--name) name=$2 ;;
		--cores) cores=$2 ;;
		--memory) memory=$2 ;;
		--disk) disk=$2 ;;
		--storage) storage=$2 ;;
		--templates) templates=$2 ;;
		--backup-storage) backup_storage=$2 ;;
		--bridge) bridge=$2 ;;
		--vlan) vlan=$2 ;;
		--ip) ip=$2 ;;
		--gateway) gateway=$2 ;;
		--dns) dns=$2 ;;
		--search-domain) search=$2 ;;
		--shared) shared=$2 ;;
		--version) version=${2#v} ;;
		--package) package=$2 ;;
		*) fail "unknown option $1; see --help" ;;
		esac
		shift 2
	done
}

# signed checks the list of checksums against the keys above.
signed() {
	local key
	{ printf 'f12 packages v1\n' && cat "$work/SHA256SUMS"; } >"$work/message"
	base64 -d "$work/SHA256SUMS.sig" >"$work/signature" 2>/dev/null || return 1
	for key in "${KEYS[@]}"; do
		# An Ed25519 key in PEM is these 12 bytes and the key.
		printf -- '-----BEGIN PUBLIC KEY-----\nMCowBQYDK2VwAyEA%s\n-----END PUBLIC KEY-----\n' "$key" >"$work/key.pem"
		openssl pkeyutl -verify -pubin -inkey "$work/key.pem" -rawin -in "$work/message" -sigfile "$work/signature" >/dev/null 2>&1 && return 0
	done
	return 1
}

# fetch sets package to a file that is safe to use.
fetch() {
	local file base sum
	if [ -n "$package" ]; then
		say "Using $package without checking its signature"
		return
	fi
	file=f12_linux_$(dpkg --print-architecture).tar.gz
	base=$RELEASES/latest/download
	[ -z "$version" ] || base=$RELEASES/download/v$version
	say "Downloading F12 ${version:-(latest release)}"
	for part in SHA256SUMS SHA256SUMS.sig "$file"; do
		curl -fsSL --proto '=https' --retry 3 -o "$work/$part" "$base/$part" ||
			fail "cannot download $base/$part"
	done
	signed || fail "the signature of this release is wrong; nothing was installed"
	[ -z "$version" ] || grep -qxF "# F12 $version" "$work/SHA256SUMS" || fail "this is not version $version"
	sum=$(awk -v file="$file" '$2 == file { print $1 }' "$work/SHA256SUMS")
	[ "$sum" = "$(sha256sum "$work/$file" | cut -d ' ' -f 1)" ] || fail "the checksum of $file is wrong"
	package=$work/$file
}

# choose_storage VARIABLE TEXT CONTENT: a menu of the storages that can hold this kind of content.
choose_storage() {
	local store type free
	local -a list=()
	while read -r store type free; do
		list+=("$store" "$(printf '%-16s %-10s %6s GB free' "$store" "$type" "$free")")
	done < <(pvesm status --content "$3" --enabled 1 | awk 'NR > 1 && $3 == "active" { printf "%s %s %d\n", $1, $2, $6 / 1048576 }')
	[ ${#list[@]} -gt 0 ] || fail "no active storage can hold this: $2"
	pick "$1" "$2" "${list[0]}" "${list[@]}"
}

# bridges lists what a container can be connected to, without those that Proxmox's firewall, Docker
# and libvirt make for themselves.
bridges() {
	{
		ip -o link show type bridge | awk -F ': ' '{ sub(/@.*/, "", $2); print $2 }'
		if command -v ovs-vsctl >/dev/null; then ovs-vsctl list-br; fi
	} | { grep -vE '^(fwbr|docker|br-|virbr)' || true; } | sort -u
}

# host_dns and host_search print what the Proxmox host uses. An address of the host itself, such as
# 127.0.0.1, is of no use in a container.
host_dns() { awk '$1 == "nameserver" && $2 ~ /^[0-9a-fA-F.:]+$/ && $2 !~ /^(127\.|::1$)/ && n < 3 { printf "%s%s", (n++ ? " " : ""), $2 }' "$RESOLV_CONF" 2>/dev/null || true; }
host_search() {
	awk '$1 == "search" || $1 == "domain" {
			found = ""
			for (i = 2; i <= NF && $i !~ /^[#;]/; i++) { sub(/\.$/, "", $i); if ($i != "") found = found (found == "" ? "" : " ") $i }
		}
		END { print (found == "" ? "none" : found) }' "$RESOLV_CONF" 2>/dev/null || echo none
}

choose_dns() {
	local all
	if [ "$ip" = dhcp ]; then
		[ -z "$dns$search" ] || fail "--dns and --search-domain need a fixed address (--ip); otherwise DHCP gives them out"
		return 0
	fi
	question dns "DNS servers\n\nUp to three, with a space between them. All of them must know your internal names, because F12 may use any of them." "$(host_dns)" dns_servers
	read -ra all <<<"${dns//,/ }"
	dns=${all[*]}
	detail question search "Search domain, or none" "$(host_search)" search_domains
}

choose_network() {
	local usual one
	local -a list=()
	usual=$(ip -o route show default | awk '{ for (i = 1; i < NF; i++) if ($i == "dev") { print $(i + 1); exit } }')
	usual=${usual%%.*} # vmbr0.20 is a VLAN on vmbr0
	for one in $(bridges); do
		list+=("$one" "$(printf '%-16s %s' "$one" "$(ip -o addr show dev "$one" 2>/dev/null | awk '$3 == "inet" { printf "%s ", $4 }')")")
	done
	[ ${#list[@]} -gt 0 ] || fail "this host has no network bridge"
	[[ " ${list[*]} " == *" $usual "* ]] || usual=${list[0]}
	pick bridge "Network bridge" "$usual" "${list[@]}"
	detail question vlan "VLAN tag, or none" none vlan_tag
	if [ -z "$ip" ] && [ "$ask" = yes ] && [ "$style" = own ]; then
		dialog --notags --menu "Address of the container" 10 76 2 dhcp "From DHCP" fixed "A fixed address"
		[ "$reply" = fixed ] || ip=dhcp
	fi
	detail question ip "Address with prefix, such as 192.0.2.10/24" dhcp fixed_address
	[ "$ip" = dhcp ] || question gateway "Gateway" "" plain_address
	choose_dns
	[ "$role" != control ] || shared=none
	case $pair in
	first) question shared "Shared address of the pair\n\nYour sites point to this address, and whichever container works has it. Choose a free one in the same network, which DHCP does not give out." "" pair_address ;;
	second) question shared "Shared address of the pair\n\nEnter the same one as for the first container." "" pair_address ;;
	*)
		shared=${shared:-none}
		question shared "" none shared_address # only checks it
		;;
	esac
}

choose_code() {
	if [ -n "$code_file" ]; then
		install -m 0600 "$code_file" "$work/join-code"
	elif [ "$ask" = yes ]; then
		local problem=''
		while :; do
			dialog --passwordbox "${problem}Join code, from Hosts > Add host on the control host (shown as stars)" 12 76
			reply=${reply//[[:space:]]/}
			[[ $reply != f12join_* ]] || break
			problem="Not possible: a join code starts with f12join_\n\n"
		done
		(umask 077 && printf '%s\n' "$reply" >"$work/join-code")
	fi
	grep -q . "$work/join-code" 2>/dev/null || fail "a proxy needs a join code; see --join-code-file"
}

# installed lists the running containers that this script made.
installed() {
	local id name
	containers=()
	while read -r id name; do
		[[ $(pct config "$id" 2>/dev/null) != *"description: F12 reverse proxy"* ]] || containers+=("$id" "$(printf '%-8s %s' "$id" "$name")")
	done < <(pct list 2>/dev/null | awk 'NR > 1 && $2 == "running" { print $1, $NF }')
}

# latest prints the version that people would get, or nothing without a connection. It is only for a hint: fetch checks signatures.
latest() {
	[ -z "$package" ] || return 0
	[ -z "$version" ] || { echo "$version" && return; }
	curl -fsSL --proto '=https' --max-time 5 "$RELEASES/latest/download/SHA256SUMS" 2>/dev/null | sed -n 's/^# F12 \([0-9.]*\)$/\1/p' || true
}

# lacks ID LATEST says how a container differs from a new one, or nothing. The update button in F12 brings the latest
# F12, but leaves the programs that containers from before 0.1.5 have; harden.sh leaves the file when they are gone.
lacks() {
	local have what=''
	have=$(pct exec "$1" -- cat /opt/f12/current/VERSION 2>/dev/null) || return 0
	[ -n "$have" ] || return 0
	if [ -n "$2" ] && [ "$have" != "$2" ] && [ "$(printf '%s\n%s\n' "$have" "$2" | sort -V | tail -1)" = "$2" ]; then what="has $have, not $2"; fi
	pct exec "$1" -- test -f /etc/apt/apt.conf.d/90f12 || what+="${what:+, and }more programs than it needs"
	printf '%s' "$what"
}

# offer_refresh comes before the other menus if a container here is older than a new one would be.
offer_refresh() {
	local newest missing i first=''
	local -a older=()
	[ ${#containers[@]} -gt 0 ] || return 0
	say "Looking at the F12 containers on this host"
	newest=$(latest)
	for ((i = 0; i < ${#containers[@]}; i += 2)); do
		missing=$(lacks "${containers[i]}" "$newest")
		[ -z "$missing" ] || older+=("${containers[i]}" "Refresh ${containers[i]}  $missing")
	done
	[ ${#older[@]} -gt 0 ] || return 0
	pick first "You have F12 here, but not as a new container would be. Refresh it?" "${older[0]}" \
		"${older[@]}" new "Not now       Set up another container"
	[ "$first" != new ] || return 0
	action=refresh ctid=$first
}

# choose_setup asks what people want to have, and sets the role that this container needs for it.
choose_setup() {
	local setup=''
	if [ -n "$role" ] || [ "$ask" = no ]; then
		pick role "Role" aio aio "" control "" proxy ""
		return
	fi
	installed
	offer_refresh
	[ "$action" = create ] || return 0
	pick setup "What do you want to set up?" solo \
		solo "One container   F12 on its own. Choose this if you are not sure" \
		first "Pair, first     F12 that shares an address with a second container" \
		second "Pair, second    Only traffic; takes over when the first one fails" \
		control "Settings only   For proxies elsewhere; carries no traffic itself" \
		proxy "Extra proxy     Only traffic, with an address of its own" \
		${containers:+refresh "Refresh         Bring an F12 container that you have up to date"}
	case $setup in
	refresh) action=refresh && pick ctid "Which container?" "${containers[0]}" "${containers[@]}" ;;
	solo) role=aio ;;
	first) role=aio pair=first ;;
	second) role=proxy pair=second ;;
	*) role=$setup ;;
	esac
}

# in_words says what the container will do, for the last question.
in_words() {
	case $role in
	aio) echo "everything: settings and traffic" ;;
	control) echo "settings only, no traffic" ;;
	proxy) echo "traffic only, joins a control host" ;;
	esac
}

choose() {
	if [ "$ask" = yes ]; then
		command -v whiptail >/dev/null || fail "the menus need whiptail; use --yes and options"
		(: </dev/tty) 2>/dev/null || fail "no terminal for the menus; use --yes and options"
	fi
	choose_setup
	[ "$action" = create ] || return 0
	pick style "Size, name and network of the container" quick \
		quick "Defaults: 2 cores, 2 GB memory, 8 GB disk, address from DHCP" \
		own "Choose everything myself"
	detail question ctid "Container ID" "$(pvesh get /cluster/nextid)" free_id
	detail question name "Host name" f12 host_name
	detail question cores "Processor cores" 2 number
	detail question memory "Memory in MB" 2048 number
	detail question disk "Disk in GB" 8 number
	choose_storage storage "Storage for the disk of the container" rootdir
	choose_storage templates "Storage for the Debian template" vztmpl
	choose_network
	[ "$role" != proxy ] || choose_code
	[ "$ask" = yes ] || return 0
	local gate='' names="from DHCP" both="$shared, with the other container of the pair"
	[ "$shared" != none ] || both="none"
	[ "$ip" = dhcp ] || gate=" through $gateway" names="$dns (search domain: $search)"
	dialog --yes-button Create --no-button Cancel --yesno "Create this container?

  Runs       $(in_words)
  ID, name   $ctid, $name
  Size       $cores cores, $memory MB memory, $disk GB disk
  Storage    $storage (template on $templates)
  Network    $bridge, VLAN $vlan
  Address    $ip$gate
  DNS        $names
  Shared     $both" 19 76
}

upgrade_debian() {
	pct exec "$ctid" -- sh -c 'export DEBIAN_FRONTEND=noninteractive LC_ALL=C
		apt-get update -qq && apt-get -y -qq -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold upgrade --with-new-pkgs &&
		apt-get -y -qq install --no-install-recommends ca-certificates nftables' >"$work/apt.log" 2>&1
}

create() {
	local template net
	local -a names=()
	template=$(pveam list "$templates" | awk '/debian-13-standard/ { print $1 }' | sort -V | tail -1)
	if [ -z "$template" ]; then
		say "Downloading the Debian 13 template"
		pveam update >/dev/null
		template=$(pveam available --section system | awk '/debian-13-standard/ { print $2 }' | sort -V | tail -1)
		[ -n "$template" ] || fail "Proxmox offers no Debian 13 template"
		pveam download "$templates" "$template" >/dev/null
		template=$templates:vztmpl/$template
	fi
	net=name=eth0,bridge=$bridge,ip=$ip
	[ "$ip" = dhcp ] || net+=,gw=$gateway
	[ "$vlan" = none ] || net+=,tag=$vlan
	if [ "$ip" != dhcp ]; then
		names=(--nameserver "$dns")
		# Without a search domain of its own, the container gets the one of the host. "invalid" never exists (RFC 2606).
		if [ "$search" != none ]; then names+=(--searchdomain "$search"); elif [ "$(host_search)" != none ]; then names+=(--searchdomain invalid); fi
	fi
	say "Creating container $ctid ($name)"
	# Debian 13 needs nesting for the protection that systemd gives its services.
	pct create "$ctid" "$template" --hostname "$name" --unprivileged 1 --features nesting=1 --ostype debian \
		--cores "$cores" --memory "$memory" --swap 512 --rootfs "$storage:$disk" --net0 "$net" "${names[@]}" --onboot 1 \
		--description "F12 reverse proxy ($role). Administration: port 8181" >/dev/null
	created=$ctid
	pct start "$ctid"
	network
	say "Updating Debian"
	upgrade_debian || { tail -20 "$work/apt.log" >&2 && fail "Debian could not be updated"; }
	if [ "$role" = proxy ]; then
		pct exec "$ctid" -- install -d -m 0755 /etc/f12
		pct push "$ctid" "$work/join-code" /etc/f12/join-code --perms 0600
	fi
}

network() {
	say "Waiting for the network"
	for _ in $(seq 60); do
		pct exec "$ctid" -- getent hosts deb.debian.org >/dev/null 2>&1 && return
		sleep 1
	done
	fail "the container cannot look up names${dns:+ with DNS server $dns}; check it, and the bridge, VLAN, address and gateway"
}

# in_package runs a command with the unpacked package in /root/f12-package.
in_package() {
	pct push "$ctid" "$package" /root/f12.tar.gz
	# shellcheck disable=SC2016 # the shell in the container fills these in
	pct exec "$ctid" -- sh -c 'set -e
		rm -rf /root/f12-package && mkdir /root/f12-package
		trap "rm -rf /root/f12-package /root/f12.tar.gz" EXIT
		tar -xzf /root/f12.tar.gz -C /root/f12-package --no-same-owner
		"$@"' in_package "$@"
}

# harden leaves only what F12 needs. A restart shows that the container still works without the rest, and ends programs that are gone.
harden() {
	say "Removing everything that F12 does not need"
	"$@" >"$work/harden.log" 2>&1 || { tail -20 "$work/harden.log" >&2 && fail "the container could not be hardened"; }
	pct reboot "$ctid" --timeout 60
	network
}

# as_f12 runs a program with the settings and the rights of the F12 in the container.
as_f12() {
	# shellcheck disable=SC2016 # the shell in the container fills these in
	pct exec "$ctid" -- sh -c 'set -a && . /etc/f12/f12.env && exec setpriv --reuid f12 --regid f12 --init-groups "$@"' as_f12 "$@"
}

# go_back runs when a refresh did not work, whatever the reason.
go_back() {
	local -a back=(pct rollback "$ctid" "$undo")
	if [ -n "$restore_to" ]; then
		back=(pct restore "$ctid" "$undo" --storage "$restore_to" --force 1)
		say "Going back to the backup $undo. This takes some minutes; do not close this window"
		pct stop "$ctid" >/dev/null 2>&1
	else
		say "Going back to the snapshot $undo"
	fi
	if "${back[@]}" >/dev/null && { [[ $(pct status "$ctid") == *running* ]] || pct start "$ctid"; }; then
		say "Container $ctid is as it was before. The reason is above"
	else
		printf 'f12-lxc: this did not work either. Try it again: pct stop %s; %s; pct start %s\n' "$ctid" "${back[*]}" "$ctid" >&2
	fi
}

# make_way_back makes a snapshot, or a backup where Proxmox cannot do that: on some storages, and with folders of the host.
make_way_back() {
	local at
	at=before-refresh-$(date +%Y%m%d-%H%M%S)
	[ "$way_back" = yes ] || { say "Without a snapshot or a backup, as you asked" && return; }
	say "Making the snapshot $at"
	if pct snapshot "$ctid" "$at" --description "Before f12-lxc.sh refresh" >"$work/snapshot.log" 2>&1; then
		undo=$at
		return
	fi
	say "This container cannot have a snapshot ($(tail -1 "$work/snapshot.log")), so it gets a backup"
	make_backup
}

backups() { pvesm list "$backup_storage" --content backup --vmid "$ctid" | awk 'NR > 1 { print $1 }' | sort; }

make_backup() {
	local root
	[ -n "$(pvesm status --content backup --enabled 1 | awk 'NR > 1 && $3 == "active"')" ] ||
		fail "no storage of this Proxmox host takes backups, so nothing was changed. Allow backups on one under Datacenter > Storage, or use --without-backup if you have one elsewhere"
	choose_storage backup_storage "Storage for the backup, which is the way back if something goes wrong" backup
	root=$(pct config "$ctid" | sed -n 's/^rootfs: \([^:,]*\):.*/\1/p')
	[ -n "$root" ] || fail "cannot see on which storage container $ctid is, so nothing was changed"
	backups >"$work/backups"
	say "Making a backup on $backup_storage. This takes some minutes; sites can stop for a moment"
	# --remove 0: older backups stay, whatever the storage says about that.
	vzdump "$ctid" --storage "$backup_storage" --mode snapshot --compress zstd --remove 0 --notes-template "Before f12-lxc.sh refresh" >"$work/backup.log" 2>&1 ||
		{ tail -5 "$work/backup.log" >&2 && fail "the backup did not work, so nothing was changed"; }
	undo=$(backups | comm -13 "$work/backups" - | tail -1)
	[ -n "$undo" ] || fail "cannot find the new backup on $backup_storage, so nothing was changed"
	restore_to=$root
}

# lost prints the sites that answered before and do not any more. A site that was down before does not count.
lost() { awk 'NR == FNR { before[$2] = $1; next } { after[$2] = $1 } END { for (s in before) if (before[s] > 0 && before[s] < 500 && (after[s] + 0 == 0 || after[s] >= 500)) print s }' "$work/before" "$work/after" | sort; }

# still_answers waits until F12 and its sites work again. After a start, F12 has to look first which servers are there.
still_answers() {
	say "Looking whether F12 and its sites answer"
	for _ in $(seq 30); do
		if as_f12 /opt/f12/current/bin/f12-launcher health >/dev/null 2>&1 &&
			pct exec "$ctid" -- /usr/local/bin/f12 sites >"$work/after" 2>/dev/null && [ -z "$(lost)" ]; then
			return
		fi
		sleep 2
	done
	[ ! -s "$work/after" ] || lost | sed 's/^/  does not answer any more: /' >&2
	fail "F12 or some of its sites do not answer after the refresh"
}

# refresh brings an older container to what a new one would be. Settings, certificates and the address stay.
refresh() {
	local mode helper=no
	pct exec "$ctid" -- test -f /etc/f12/f12.env || fail "there is no running F12 in container $ctid"
	mode=$(pct exec "$ctid" -- sed -n 's/^F12_MODE=//p' /etc/f12/f12.env)
	if [ "$ask" = yes ]; then
		dialog --yes-button Refresh --no-button Cancel --defaultno --yesno "Refresh container $ctid?

It gets the latest F12 and all updates of Debian, loses everything that F12 does not need, and restarts. Sites on it are away for a moment, unless another host shares the address.

This also removes the SSH server and programs that you installed there. Settings, certificates and the address stay.$([ "$mode" != data-plane ] || printf '\n\nThis one only carries traffic: refresh its control host first.')" 20 76
	fi
	fetch
	say "Asking the sites, to compare later"
	# shellcheck disable=SC2016 # the shell in the container fills these in
	in_package sh -c 'set -a && . /etc/f12/f12.env && exec /root/f12-package/lib/f12 sites' >"$work/before" 2>"$work/sites.log" ||
		{ tail -3 "$work/sites.log" >&2 && fail "cannot ask the sites, so nothing was changed. F12 has to run there, and refresh needs version 0.1.6 or later"; }
	if pct exec "$ctid" -- test -S /run/f12-base.sock; then helper=yes; fi
	make_way_back
	say "Updating Debian"
	upgrade_debian || { tail -20 "$work/apt.log" >&2 && fail "Debian could not be updated"; }
	install_package
	harden pct exec "$ctid" -- /opt/f12/current/harden.sh
	[ "$helper" = yes ] || pct exec "$ctid" -- /opt/f12/current/bin/f12-launcher base automatic-on
	still_answers
	say "Done. $(grep -c . "$work/before" || true) site names were compared, and none was lost"
	[ -z "$restore_to" ] || say "The backup before it is $undo. Delete it when you do not need it any more: pvesm free $undo"
	[ -n "$restore_to" ] || [ -z "$undo" ] || say "The snapshot takes more and more space. Delete it in some days: pct delsnapshot $ctid $undo"
	undo=''
}

install_package() {
	local mode=aio
	case $role in control) mode=control-plane ;; proxy) mode=data-plane ;; esac
	say "Installing F12"
	in_package /root/f12-package/install.sh "$mode"
}

share() {
	say "Setting up the shared address"
	pct exec "$ctid" -- /opt/f12/current/share.sh "$1" || fail "the shared address does not work yet; F12 itself is installed. Try again: bash f12-lxc.sh share $ctid $1"
}

# setup_code prints the code of the F12 that runs now. Each start makes a new one, and share restarts F12.
setup_code() {
	local run code
	run=$(pct exec "$ctid" -- systemctl show -p InvocationID --value f12)
	for _ in $(seq 30); do
		code=$(pct exec "$ctid" -- journalctl "_SYSTEMD_INVOCATION_ID=$run" -o cat --no-pager | sed -n '/not set up yet/s/.*code=//p' | tail -1)
		[ -z "$code" ] || break
		sleep 1
	done
	printf '%s' "$code"
}

report() {
	local address code
	address=$(pct exec "$ctid" -- hostname -I | awk '{ print $1 }')
	if [ "$role" = proxy ]; then
		say "Waiting for the control host"
		for _ in $(seq 30); do
			if pct exec "$ctid" -- journalctl -u f12 -o cat --no-pager | grep -F "this host has joined" >/dev/null; then
				say "Done. The proxy at $address has joined; it is under Hosts on the control host"
				return
			fi
			sleep 1
		done
		pct exec "$ctid" -- journalctl -u f12 -o cat --no-pager -n 5 >&2
		say "F12 runs at $address, but has not joined yet. It needs to reach port 8182 of the control host, with a code that is still valid"
		return
	fi
	code=$(setup_code)
	say "Done. Open https://$address:8181 (the browser warns once: F12 made this certificate itself)"
	if [ -n "$code" ]; then
		say "Setup code: $code"
	else
		say "The setup code is not in the log yet. Look for it with: pct exec $ctid -- journalctl -u f12 | grep 'not set up yet'"
	fi
	[ "$pair" != first ] || say "For the second container: choose Hosts > Add host in F12, then run this script again and choose \"Pair, second\""
}

read_options "$@"
[ "$(id -u)" = 0 ] || fail "run this as root on the Proxmox host"
command -v pct >/dev/null || fail "this is not a Proxmox VE host"
[ -z "$package" ] || [ -f "$package" ] || fail "there is no file $package"
if [ "$action" = update ]; then
	pct exec "$ctid" -- test -f /etc/f12/f12.env || fail "there is no running F12 in container $ctid"
	fetch
	say "Updating Debian"
	upgrade_debian || say "Debian could not be updated, so only F12 is. Try again in F12, under System"
	install_package
	exit 0
fi
if [ "$action" = harden ]; then
	pct exec "$ctid" -- test -f /opt/f12/current/harden.sh || fail "container $ctid has no F12 0.1.5 or later; update it first"
	if [ "$ask" = yes ]; then
		dialog --yes-button Remove --no-button Cancel --defaultno --yesno "Remove everything that F12 does not need from container $ctid, and restart it?\n\nThis also removes the SSH server and programs that you installed there. Settings and data of F12 stay. Make a backup first." 14 76
	fi
	harden pct exec "$ctid" -- /opt/f12/current/harden.sh
	say "Done. Security fixes for the rest are under System in F12"
	exit 0
fi
if [ "$action" = share ]; then
	[ "$shared" != none ] || shared=off
	share "$shared"
	exit 0
fi
if [ "$action" = create ]; then choose; fi
if [ "$action" = refresh ]; then
	refresh
	exit 0
fi
fetch
create
harden in_package /root/f12-package/harden.sh
install_package
pct exec "$ctid" -- /opt/f12/current/bin/f12-launcher base automatic-on # security fixes, every night
[ "$shared" = none ] || [ "$shared" = off ] || share "$shared"
created=''
report
