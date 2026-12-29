#!/bin/bash
# Leaves only what F12 needs in its container. f12-lxc.sh runs it inside a new one, before F12 is installed there.
# In an existing container it removes programs that somebody may have added, so there you have to ask for it.
#
# The template of Proxmox is a general Debian: with an SSH server, a mail server, Python and tools that also help an
# intruder. What stays: systemd, apt for updates, the network, a shell for apt and "pct enter", and Keepalived.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive LC_ALL=C

[ "$(id -u)" = 0 ] || { echo "f12: run this as root" >&2; exit 1; }
# Elsewhere, SSH may be the only way in.
[ "$(systemd-detect-virt --container || true)" != none ] || { echo "f12: this is only for containers" >&2; exit 1; }

# Whatever they need stays too, and so does what Debian marks as essential.
keep=(apt base-files base-passwd bash ca-certificates debian-archive-keyring ifupdown init iproute2 isc-dhcp-client
	libpam-modules login nano netbase nftables passwd procps systemd systemd-sysv tzdata util-linux)
for one in keepalived locales; do
	if dpkg -s "$one" >/dev/null 2>&1; then keep+=("$one"); fi
done
options=(-y -q -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold)

apt-get "${options[@]}" install --no-install-recommends "${keep[@]}"
mapfile -t all < <(dpkg-query -W -f '${binary:Package}\n')
apt-mark auto "${all[@]}" >/dev/null
apt-mark manual "${keep[@]}" >/dev/null
apt-get "${options[@]}" -o APT::AutoRemove::RecommendsImportant=false -o APT::AutoRemove::SuggestsImportant=false autoremove --purge
mapfile -t left < <(dpkg-query -W -f '${db:Status-Abbrev} ${binary:Package}\n' | awk '$1 == "rc" || $1 == "ic" { print $2 }')
[ ${#left[@]} = 0 ] || dpkg --purge "${left[@]}"
apt-get clean

# ifupdown takes the place of ifupdown2, which needs Python. Without this, the network stays away after a restart.
systemctl enable --quiet networking
systemctl mask --quiet systemd-modules-load # the host loads them

# Only root uses this system, and root needs none of these to have its rights.
for one in chfn chsh gpasswd mount newgrp passwd su umount; do
	[ ! -f "/usr/bin/$one" ] || dpkg-statoverride --list "/usr/bin/$one" >/dev/null || dpkg-statoverride --update --add root root 0755 "/usr/bin/$one"
done
rm -rf /usr/share/doc-base /var/cache/man

# Nothing new comes in by a recommendation. This comes last: F12 sees by this file that the container is done.
printf 'APT::Install-Recommends "false";\nAPT::Install-Suggests "false";\n' >/etc/apt/apt.conf.d/90f12
echo "$(dpkg-query -W -f '${db:Status-Abbrev}\n' | grep -c '^ii') packages are left."
