# More than one host

| Setup | Files | Use it for |
|---|---|---|
| Everything in one container | `deploy/aio` | One machine at home |
| Settings and traffic apart | `deploy/stack` | One machine; the proxy joins by itself. Reuses the `/data` of an all-in-one installation, and back |
| An LXC container on Proxmox | `deploy/lxc/f12-lxc.sh` | Each of the roles, without Docker |
| Further hosts | `deploy/enterprise/compose.data-plane.yaml` | Machines that only carry traffic, for example at the edge |

To add a host, publish port 8182 on the control container, choose **Hosts > Add host** and start the
compose file it shows on the new machine, or paste the code into the script for Proxmox. The code works once, for 15 minutes. The new host opens
the connection, so a firewall needs one rule: from the host to port 8182 of the control host.

- **Groups.** A host only gets the sites, certificates and keys of its group. Give hosts that face the internet their own.
  A wildcard certificate goes to every group with a site it covers.
- **When the control host is away,** the others keep serving, also after a restart. Each keeps an encrypted copy of
  its last settings in its data directory (`settings.sealed`). It holds the private keys of its sites, and the key to it is beside it in
  `secrets.key`: that protects a copied file, not a stolen disk. Set `F12_ENCRYPTION_KEY_FILE` to keep the key elsewhere, or
  `F12_KEEP_SETTINGS=false` to keep settings in memory only. A host that was removed deletes its copy.
- **Names of backends** are looked up by each host itself, so a Docker name must be known on that machine.
- **The connection** of each host is on the Hosts page: how fast the control host answers it, since when it is
  connected, and how many reports got no answer in the last 10 minutes.
- **Who carries a site** is on the page of the site: requests, errors and share of each host.
- **Removing a host** ends its access at once. It keeps its last settings until you stop its container.
- **A host that refuses new settings** stops that change for all, and F12 says which one it was. Hosts that are
  away, or had a problem of their own before, do not.
- Update the control host first. **System > Versions of the hosts** then gives its version to the others, one after the other. Each host
  checks the signature itself, and the first one that fails ends it. From 0.1.2 on, hosts can do this. An older host, another proxy
  engine or another kind of processor needs a new container image; the page has the commands.

- **Updates of Debian** below each host in a Proxmox container are under **System** too, see [Proxmox](proxmox.md#updates-of-debian).

`docker compose exec control f12 node list`, `node token create` and `node revoke` do the same without a browser.

| Setting | Purpose |
|---|---|
| `F12_MODE` | `aio`, `control-plane` or `data-plane`; set by each image |
| `F12_JOIN_CODE`, `F12_JOIN_CODE_FILE` | The code for a new host. It is not needed again after joining |
| `F12_KEEP_SETTINGS=false` | On a host that only carries traffic: no copy of the settings on disk |
| `F12_JOIN_DIR`, `F12_JOIN_ADDRESS` | On a control host: where to leave codes for the proxy beside it, and its own address |

## Two containers with one address

On Proxmox, an all-in-one container and one proxy can share an address. Sites point to it, and whichever container works has it.

1. Choose a free address in the same network that DHCP does not give out. Run the script, choose **Pair, first** and enter that address.
   Without menus, use `--shared ADDRESS`. For a container you already have: `bash f12-lxc.sh share ID ADDRESS`.
2. Choose **Hosts > Add host** in F12. Run the script again, choose **Pair, second** and enter the same address and the code.
3. Let your sites, or the port forwarding of your router, lead to the shared address. For the administration page, keep using the
   address of the all-in-one container.

- **Who has it** is on the Hosts page. It stays where it is until something changes, so it does not go back by itself.
- **Before an update,** choose **Take out of service** for the host. The other one takes over at once. Connections that are open at
  that moment, such as downloads and WebSockets, may break. Update it, then choose **Back in service**. F12 refuses to take the last working host of a group out of service.
- **After a crash,** the other host has the address in about 3 seconds.
- Without the all-in-one container the proxy keeps serving, but nobody can change settings or renew certificates.
- Keepalived inside the containers does this with VRRP. The last number of the address is its router ID, which nothing else in the
  network may use. VRRP is not protected: any machine in this network could take the address, as it could with ARP.

This also works with a load balancer in front of the hosts that asks port 8183.

## One host tries new settings first

Where a group has at least two working hosts, one of them gets new settings and new firewall rules first. The others keep the old ones
until it has run for 10 seconds without trouble. F12 takes the settings back, and tells you why, if that host

- refuses them, or its proxy stops working,
- goes silent, or
- answers a site with many more server errors than the other hosts at the same time (20 percentage points, from 20 requests on each).

A site with less traffic is not judged by its errors, so look at it yourself after a change. **System > Traffic** sets the time, from 0
to 60 seconds; with 0, the first host only has to accept the settings. Use that to publish a change that is meant to
cause errors. Going back to an earlier version never waits.

## Two control hosts

Sites do not need the control host, so one is enough for most. To change settings and renew certificates even when a
machine fails, run two of them on a PostgreSQL database (version 14 or newer):
`deploy/enterprise/compose.control-plane.yaml`. One is active, the other waits.

- **After a failure** the other one takes over within about 15 seconds, and within about 3 after an orderly stop. Sites keep running,
  and you stay signed in.
- **One name for both.** Let one DNS name point to both machines and use it to add hosts: they try each address, and only the
  active one answers. A load balancer must pass TLS through and check port 8182 with a TCP connection.
- **Never two at once.** The database refuses changes from a control host that has lost its turn, even if that one does not
  know yet.
- **The connection is encrypted** and the server's certificate is checked, unless `sslmode` in the URL says otherwise.
- **Backups** of the database are yours to make. Keep the encryption key too: without it, the backup is of no use.
- **Updates** happen by starting the new image, on the waiting host first.
- **If PostgreSQL itself is away,** sites keep running, but the interface is not available.

### Move an existing installation to PostgreSQL

Settings, history, users, certificates, hosts and rules move together. Everybody signs in again.

1. Create an empty database, owned by a user for F12. Its encoding must be UTF8.
2. Copy the encryption key to where the new control hosts read it. If you never set one, it is in `/data/secrets.key`.
3. Stop F12. Sites on other hosts keep running; traffic through an all-in-one container stops.
4. Try the move, on the machine with the old data and with the environment of `compose.control-plane.yaml`. Then run it
   again without `-check`:

```sh
docker run --rm -v f12-data:/data -v ./secrets:/run/secrets:ro \
  -e F12_DATABASE_URL="postgres://f12@db.example.com/f12?sslrootcert=/run/secrets/database-ca" \
  -e F12_DATABASE_PASSWORD_FILE=/run/secrets/database-password \
  --entrypoint f12 ghcr.io/roobir/f12-control-plane:0.1 migrate db -check
```

5. Start the control hosts. If they have a new address, add the proxies again.

The move is one transaction. F12 compares every row, opens every secret from the copy, and only then finishes; if anything goes
wrong before that, PostgreSQL holds no installation and the old one works as before. `-events` also moves what the attack filter found.
Afterwards the old data stays where it is, and F12 refuses to start on it, so two installations cannot drift apart. The
message says how to go back.

### Settings

| Setting | Purpose |
|---|---|
| `F12_DATABASE_URL` | `postgres://user@host/database`, without a password. Without it, F12 uses SQLite in `/data` |
| `F12_DATABASE_PASSWORD_FILE`, `F12_DATABASE_PASSWORD` | The password. A changed file works at once |
| `F12_SHARED_ADDRESS` | An address that this host shares with another one, for the Hosts page. `share.sh` sets it |
| `F12_NAME` | Name on the Hosts page. Default: the host name |

## Load balancers in front of F12

Every host that carries traffic answers `http://<host>:8183/health`: 200 while it wants traffic, 503 as soon as it is about to
stop, and nothing before it has its settings. Publish the port only to the load balancer. Set `F12_STOP_DELAY` (such as `6s`, at
most `60s`) to the time the load balancer needs to notice; F12 keeps serving that long. The stop timeout of the container must be at least 30 seconds longer.

Without a load balancer, two machines can share one address with Keepalived: see `deploy/enterprise/keepalived`.

## Kubernetes

The Helm chart in `deploy/helm/f12` starts two control hosts and two proxies. It needs Kubernetes 1.27 or newer, a
PostgreSQL database and a Secret with the encryption key and the database password; `values.yaml` describes both.

```sh
helm install f12 deploy/helm/f12 --set database.url="postgres://f12@db.example.com/f12?sslrootcert=/run/secrets/f12/database-ca"
```

- The notes after the installation show how the proxies join. Each one needs its own code, so there is no automatic scaling.
- The Service of the control hosts always leads to the active one. F12 may change that one EndpointSlice; Kubernetes can only
  grant creating them for the whole namespace, so give F12 a namespace of its own.
- F12 does not read Ingress or Gateway objects. Sites are set up in its interface.
- Updates: `helm upgrade` replaces one host at a time.
