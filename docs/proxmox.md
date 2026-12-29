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

- **Updates of F12** work from the interface, as in Docker. For a new Envoy, run the script with `update ID`; it interrupts
  traffic for a moment, and goes back if the new version does not start.
- **Updates of Debian** are under **System** in F12, see below.
- In the container, `f12 reset-password NAME` and the other commands work as root. The log is `journalctl -u f12`.
- **Settings** are in `/etc/f12/f12.env`, the data to back up in `/var/lib/f12`. A Proxmox backup of the container has both, and the
  encryption key too.
- F12 listens on 8080 and 8443 like in every other setup; `f12-ports.service` leads ports 80 and 443 there.

## Updates of Debian

**System > Base system** shows which updates wait on each host and which of them are security fixes. Open a host for a window that installs them, with the
progress and what the system says. Sites keep working; a service that still runs on replaced files is started again, and if only a restart
of the container helps, the page says so and offers it.

Security fixes install themselves every night in containers made with 0.1.5 or later. For older ones, turn it on there. Everything else waits for you.

A container from before 0.1.5 needs `update ID` once, as F12 itself has no rights to change the system: a small helper of root does it,
which only knows the commands look, install, restart, and nightly fixes on or off. F12 cannot give it anything else.

With Docker or Kubernetes there is nothing to update inside: a new version of the image replaces all of it.

## What is in the container

The Debian template of Proxmox is a general system. The script removes what F12 does not need, such as the SSH and mail servers, Python and
programs that run with the rights of root: about 120 of 250 packages stay, and only the ports of F12 are open. A shell stays for `apt` and
`pct enter`, but the F12 service cannot start it, nor any program besides its own.

`f12-lxc.sh harden ID` does the same with a container from before 0.1.5. **It also removes programs that you installed there**, so make a
backup first. The images for Docker have no shell and no package manager at all.
