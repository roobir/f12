#!/bin/bash
# Stands in for the commands of Proxmox VE with real containers of plain LXC, made from the real template of Proxmox:
#   TEMPLATE=debian-13-standard_...tar.zst test/lxc/lxc-pct.sh SETUP_DIR
# writes pct, pvesh, pveam, pvesm and qm to that directory. Put it first in PATH and run deploy/lxc/f12-lxc.sh --yes.
# Run it as root on a machine to throw away, with the packages lxc, uidmap and zstd.
set -euo pipefail
home=/var/lib/lxc

if [ "$(basename "$0")" = lxc-pct.sh ]; then
	mkdir -p "$1"
	for name in pct pvesh pveam pvesm qm vzdump; do install -m 0755 "$0" "$1/$name"; done
	realpath "$TEMPLATE" >"$1/template"
	exit 0
fi

make() { # ID TEMPLATE OPTIONS...: only the options that matter here
	local id=$1 dir=$home/$1 net='' name=f12
	shift 2
	while [ $# -gt 0 ]; do
		case $1 in --net0) net=$2 ;; --hostname) name=$2 ;; esac
		shift 2
	done
	grep -q '^root:' /etc/subuid || { echo root:100000:65536 | tee -a /etc/subuid >>/etc/subgid; }
	mkdir -p "$dir/rootfs" && chown 100000:100000 "$dir/rootfs" && chmod 755 "$dir"
	cat >"$dir/config" <<TEXT
lxc.include = /usr/share/lxc/config/common.conf
lxc.include = /usr/share/lxc/config/userns.conf
lxc.include = /usr/share/lxc/config/nesting.conf
lxc.idmap = u 0 100000 65536
lxc.idmap = g 0 100000 65536
lxc.apparmor.profile = generated
lxc.apparmor.allow_nesting = 1
lxc.rootfs.path = dir:$dir/rootfs
lxc.uts.name = $name
lxc.net.0.type = veth
lxc.net.0.link = lxcbr0
lxc.net.0.flags = up
TEXT
	zstd -dcq "$(cat "$(dirname "$0")/template")" | lxc-usernsexec -m b:0:100000:65536 -- tar -C "$dir/rootfs" --numeric-owner --exclude='./dev/*' -xpf -
	{
		printf 'auto lo\niface lo inet loopback\n\nauto eth0\n'
		if [[ $net == *ip=dhcp* ]]; then
			echo 'iface eth0 inet dhcp'
		else
			[[ $net =~ ip=([^,]*),gw=([^,]*) ]]
			printf 'iface eth0 inet static\n\taddress %s\n\tgateway %s\n' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}"
			echo 'nameserver 10.0.3.1' >"$dir/rootfs/etc/resolv.conf"
		fi
	} >"$dir/rootfs/etc/network/interfaces"
	echo "$name" >"$dir/rootfs/etc/hostname"
}

case $(basename "$0") in
pvesh) for ((i = 120; ; i++)); do [ -d "$home/$i" ] || { echo "$i" && exit 0; }; done ;;
qm) exit 1 ;;
vzdump) mkdir -p "$home/.dump" && tar -C "$home/$1" --numeric-owner --xattrs -cf - . | zstd -q -1 -o "$home/.dump/$1-$(date +%s).tar.zst" ;;
pvesm)
	if [ "$1" = list ]; then
		echo Volid
		for f in "$home"/.dump/*; do [ ! -e "$f" ] || echo "local:backup/$(basename "$f")"; done
		exit 0
	fi
	printf 'Name Type Status Total Used Available %%\nlocal dir active 99999999 1 52428800 1%%\n'
	;;
pveam) [ "$1" != list ] || echo "local:vztmpl/debian-13-standard_13.6-1.tar.zst" ;;
pct)
	command=$1 id=$2
	shift 2
	case $command in
	status) [ -d "$home/$id" ] && echo "status: $(lxc-info -n "$id" -sH | tr '[:upper:]' '[:lower:]')" ;;
	config) echo "rootfs: local:$id/disk" ;;
	stop) lxc-stop -n "$id" -k ;;
	restore)
		rm -rf "${home:?}/$id" && mkdir "$home/$id" && chmod 755 "$home/$id"
		zstd -dcq "$home/.dump/${1##*/}" | tar -C "$home/$id" --numeric-owner --xattrs -xpf -
		;;
	snapshot)
		[ -z "${NO_SNAPSHOTS:-}" ] || { echo "snapshot feature is not available" >&2 && exit 1; }
		cp -a --reflink=auto "$home/$id" "$home/.$id-$1"
		;;
	rollback)
		lxc-stop -n "$id" -k 2>/dev/null || true
		rm -rf "${home:?}/$id" && cp -a --reflink=auto "$home/.$id-$1" "$home/$id"
		;;
	create) make "$id" "$@" ;;
	start) lxc-start -n "$id" ;;
	reboot) lxc-stop -n "$id" -t 60 && lxc-start -n "$id" ;;
	exec) exec lxc-attach -n "$id" --clear-env -v PATH=/usr/sbin:/usr/bin:/sbin:/bin -v "TERM=${TERM:-dumb}" -- "${@:2}" ;;
	push)
		# shellcheck disable=SC2016 # the shell in the container fills these in
		lxc-attach -n "$id" --clear-env -v PATH=/usr/bin:/bin -- sh -c 'umask 077 && cat >"$1" && chmod "$2" "$1"' push "$2" "${4:-0644}" <"$1"
		;;
	esac
	;;
esac
