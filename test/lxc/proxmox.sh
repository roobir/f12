#!/bin/sh
# Stands in for the commands of Proxmox VE and for curl, under each of their names. The "container"
# is this machine itself. Every call is written to $FAKE/calls.
set -eu
echo "$(basename "$0") $*" >>"$FAKE/calls"
case $(basename "$0") in
pvesh) echo 120 ;;
qm) exit 1 ;;
ip)
	case "$*" in
	*"type bridge") printf '3: fwbr101i0: <UP>\n4: vmbr0: <UP>\n5: vmbr1: <UP>\n6: docker0: <UP>\n' ;;
	*"show default") echo "default via 192.0.2.1 dev vmbr1.20 proto kernel" ;;
	*) exec /usr/sbin/ip "$@" ;;
	esac
	;;
vzdump)
	[ ! -e "$FAKE/no-backups" ] || { echo "no space left" && exit 1; }
	touch "$FAKE/backup"
	;;
pvesm)
	if [ "$1" = list ]; then
		printf 'Volid Format Type Size VMID\nlocal:backup/vzdump-lxc-120-2026_01_01-00_00_00.tar.zst tar.zst backup 1 120\n'
		[ ! -e "$FAKE/backup" ] || echo 'local:backup/vzdump-lxc-120-2026_12_29-00_00_00.tar.zst tar.zst backup 1 120'
		exit 0
	fi
	printf 'Name Type Status Total Used Available %%\noff dir inactive 0 0 0 0%%\nlocal dir active 99999999 1 52428800 1%%\nfast zfspool active 99999999 1 838860800 1%%\n'
	;;
pveam)
	case $1 in
	available) printf 'system debian-12-standard_12.7-1_amd64.tar.zst\nsystem debian-13-standard_13.1-2_amd64.tar.zst\nsystem debian-13-standard_13.10-1_amd64.tar.zst\n' ;;
	esac
	;;
curl)
	while [ $# -gt 2 ]; do
		[ "$1" != -o ] || to=$2
		shift
	done
	cp "$FAKE/release/$(basename "$2")" "$to"
	;;
pct)
	command=$1 && shift 2
	case $command in
	status) exit 1 ;;
	list) ;;
	config) echo "rootfs: fast:subvol-120-disk-0,size=8G" ;;
	snapshot) [ ! -e "$FAKE/no-snapshots" ] || { echo "snapshot feature is not available" && exit 1; } ;;
	push) cp "$1" "$2" && chmod "${4:-0644}" "$2" ;;
	exec)
		shift # --
		PATH=$(dirname "$0"):/usr/sbin:/usr/bin:/sbin:/bin # Proxmox does not look into /usr/local
		case "$*" in
		*"/f12 sites"*)
			"$@" >/dev/null || exit 1 # it has to work, also when a test says what comes out
			case $* in *f12-package*) cat "$FAKE/sites-before" ;; *) cat "$FAKE/sites-after" ;; esac
			;;
		*apt-get* | getent* | *harden.sh*) ;; # the machine stays as it is
		*) exec "$@" ;;
		esac
		;;
	esac
	;;
esac
