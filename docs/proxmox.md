# Proxmox

`deploy/lxc/f12-lxc.sh` creates an unprivileged Debian 13 container and installs F12 in it as a service, without Docker. Run this in the
shell of the Proxmox host (8.4 or newer), as root:

```sh
bash -c "$(curl -fsSL https://github.com/roobir/f12/releases/latest/download/f12-lxc.sh)"
```

The first menu asks what you want to set up:

| Choice | What you get |
|---|---|
| One container | F12 on its own. You can [share an address](hosts.md#two-containers-with-one-address) with a second one later |
| Pair, first | F12 with a shared address, ready for a second container |
| Pair, second | Only traffic. It joins the first container and takes over when that one fails |
| Settings only | A control host for proxies elsewhere; it carries no traffic |
| Extra proxy | Only traffic, with an address of its own |

Options go behind a name for the script: `bash -c "$(curl ...)" f12-lxc --role proxy`. To read it first, download it with `curl -fsSLO`
and start it with `bash f12-lxc.sh`.

Menus ask what the container should do (everything, settings only, or traffic only with a join code), which storage and network bridge it uses, and
on request everything else, such as a VLAN, or a fixed address with its DNS servers. `--help` lists the options to run it without menus. It installs nothing on the Proxmox host, and only uses a package
that is signed with the release key.

- **Updates of F12** work from the interface, as in Docker. For a new Envoy, run the script with `refresh ID` or `update ID`; it interrupts
  traffic for a moment, and goes back if the new version does not start.
- **Updates of Debian** are under **System** in F12, see below.
- In the container, `f12 reset-password NAME` and the other commands work as root. The log is `journalctl -u f12`.
- **Settings** are in `/etc/f12/f12.env`, the data to back up in `/var/lib/f12`. A Proxmox backup of the container has both, and the
  encryption key too.
- F12 listens on 8080 and 8443 like in every other setup; `f12-ports.service` leads ports 80 and 443 there.

## Refresh an older container

One command brings a container to what a new one is, with its settings, certificates and address. Run it on the Proxmox host as root, with the
number of the container in place of `ID`:

```sh
bash -c "$(curl -fsSL https://github.com/roobir/f12/releases/latest/download/f12-lxc.sh)" f12-lxc refresh ID
```

Or start the script without `refresh ID`: if this host has an F12 container that is older than a new one would be, its first menu says what is
missing and offers this. A container that was only updated inside F12 is found too. **System > Base system** shows it as well.

1. It asks every site for its front page, and makes a snapshot. Some storages cannot do that, nor can Proxmox if a folder of the host is mounted in the
   container: then it makes a backup, which takes some minutes. `--backup-storage NAME` chooses where.
2. It installs the latest F12 and all updates of Debian, and removes [what F12 does not need](#what-is-in-the-container). **Programs that you installed there go too.**
3. It restarts the container and asks the sites again. If F12 or a site that worked before does not answer, or anything else fails, it goes back to the
   snapshot or the backup. What you changed in F12 in these minutes is lost then.

With several hosts, refresh the control host first, and one host of a pair after the other: meanwhile the other one has the shared address. Without a pair,
sites are away for a moment.

Without a way back, it changes nothing, unless you add `--without-backup`. At the end, it shows the command that deletes the snapshot or the backup. A
snapshot takes more and more space, so delete it after some days. If F12 uses a PostgreSQL database elsewhere, neither of them has it: back it up yourself.

## Updates of Debian

**System > Base system** shows which updates wait on each host and which of them are security fixes. Open a host for a window that installs them, with the
progress and what the system says. Sites keep working; a service that still runs on replaced files is started again, and if only a restart
of the container helps, the page says so and offers it.

Security fixes install themselves every night in containers made with 0.1.5 or later. For older ones, turn it on there. Everything else waits for you.

A container from before 0.1.5 needs `refresh ID` once, as F12 itself has no rights to change the system: a small helper of root does it,
which only knows the commands look, install, restart, and nightly fixes on or off. F12 cannot give it anything else.

With Docker or Kubernetes there is nothing to update inside: a new version of the image replaces all of it.

## What is in the container

The Debian template of Proxmox is a general system. The script removes what F12 does not need, such as the SSH and mail servers, Python and
programs that run with the rights of root: about 120 of 250 packages stay, and only the ports of F12 are open. A shell stays for `apt` and
`pct enter`, but the F12 service cannot start it, nor any program besides its own.

A container from before 0.1.5 gets there with [`refresh ID`](#refresh-an-older-container). `harden ID` only removes, without an update or a snapshot.
**Both also remove programs that you installed there.** The images for Docker have no shell and no package manager at all.
