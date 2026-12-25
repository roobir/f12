# F12

A self-hosted reverse proxy, load balancer and web application firewall. F12 drives a standard
[Envoy](https://www.envoyproxy.io) over xDS and wraps it in one container with a safe update path.

> **0.1.0 is the first public release.** Everything below works and is tested, but few people have used it yet. Try it beside what you
> have before you rely on it. See the [roadmap](docs/phase-0-design.md#12-roadmap-and-trade-offs) for what comes next.

## What it does

- Sites with wildcard certificates from Let's Encrypt (DNS-01: Cloudflare, deSEC, DigitalOcean, RFC 2136, webhook)
- Pools with weights, standby groups, health monitors, persistence, draining and forced offline
- Host rewriting: serve `app.example.com` from `app.cloud.example.com`, including redirects and cookies
- Draft, review, publish and roll back; Envoy confirms each version before it is stored
- An attack filter (WAF) per site: [Coraza](https://coraza.io) with the OWASP Core Rule Set, first learning, then blocking
- More than one host: one holds the settings, others carry traffic and keep doing so while it is away
- Blocking of known attackers with CrowdSec, on all hosts
- A second control host that takes over by itself, with PostgreSQL
- One-time codes (TOTP) for sign-in, with recovery codes
- Export and import of an installation in one encrypted file
- User accounts with four roles, sign-in for administrators with OpenID Connect, and an audit log of every change
- Scripts for what no setting covers, with templates and a trial on an example
- Certificate requests (CSR) for your own authority, and several DNS providers at once
- A dashboard with the health of F12, and an event log of all problems
- Signed updates from inside the container that never interrupt traffic and undo themselves if they fail

## A tour

Recorded with real F12 containers, two proxies and invented apps from [`demo/`](demo/).

**The dashboard** answers three questions: is everything all right, how busy is it, and who is attacking.

![The dashboard with live traffic of six sites, then the performance of one site](docs/media/dashboard.gif)

<table>
<tr>
<td width="50%"><b>A new site</b> needs a name and an address. Review it, publish it, open it.<br><img src="docs/media/new-site.gif" alt="Adding a site, publishing it and opening its page"></td>
<td width="50%"><b>A blocked visitor</b> gets a support ID. It shows you the request and the rules that stopped it.<br><img src="docs/media/attack.gif" alt="A blocked request, and looking up its support ID on the Attacks page"></td>
</tr>
<tr>
<td><b>From learning to blocking:</b> allow what is normal for the app, block the rest.<br><img src="docs/media/learning.gif" alt="Deciding on the findings of the learning report, then starting to block"></td>
<td><b>Several hosts:</b> put one on standby, for example before you update its machine.<br><img src="docs/media/hosts.gif" alt="Putting a host on standby and back in service"></td>
</tr>
<tr>
<td><b>Every version is kept,</b> and you can go back to any of them.<br><img src="docs/media/versions.gif" alt="Going back to an earlier version"></td>
<td><b>Search from anywhere,</b> a Quick and an Enterprise view, and five colour schemes.<br><img src="docs/media/views.gif" alt="Searching for a site, switching to the Enterprise view and trying the colours"></td>
</tr>
</table>

## Run it

With Docker:

```sh
mkdir f12 && cd f12
curl -fsSLO https://raw.githubusercontent.com/roobir/f12/v0.1.0/deploy/aio/compose.yaml
docker compose up -d
docker compose logs f12 | grep code=     # the one-time setup code
```

Then open `https://<host>:8181` and enter the code. The browser warns once, because F12 made this certificate itself.

To build the image yourself: `docker build -f deploy/docker/Dockerfile --target aio -t ghcr.io/roobir/f12-aio:0.1 .`
On Proxmox, F12 also runs [without Docker](#proxmox).

Locked out? `docker compose exec f12 f12 reset-password NAME` prints a temporary password and turns one-time codes off for that user.

The administration port is `https://<host>:8181`. Do not expose it to the internet.

| Setting | Purpose |
|---|---|
| `F12_ENCRYPTION_KEY_FILE` | File with your own key (`openssl rand -base64 32`). Default: generated in `/data/secrets.key` |
| `F12_DISABLE_SELF_UPDATE=true` | Only update by replacing the image |
| `F12_UPDATE_SOURCE` | Address of a release list on an internal mirror |

Everything is optional. **Back up `/data`**: it holds the configuration, the certificates and, by default, the encryption key.

## More than one host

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
- Update the control host first. The others follow their container image, not updates from the interface.

`docker compose exec control f12 node list`, `node token create` and `node revoke` do the same without a browser.

| Setting | Purpose |
|---|---|
| `F12_MODE` | `aio`, `control-plane` or `data-plane`; set by each image |
| `F12_JOIN_CODE`, `F12_JOIN_CODE_FILE` | The code for a new host. It is not needed again after joining |
| `F12_KEEP_SETTINGS=false` | On a host that only carries traffic: no copy of the settings on disk |
| `F12_JOIN_DIR`, `F12_JOIN_ADDRESS` | On a control host: where to leave codes for the proxy beside it, and its own address |

### Two containers with one address

On Proxmox, an all-in-one container and one proxy can share an address. Sites point to it, and whichever container works has it.

1. Choose a free address in the same network that DHCP does not give out. Run the script, choose **Pair, first** and enter that address.
   Without menus, use `--shared ADDRESS`. For a container you already have: `bash f12-lxc.sh share ID ADDRESS`.
2. Choose **Hosts > Add host** in F12. Run the script again, choose **Pair, second** and enter the same address and the code.
3. Let your sites, or the port forwarding of your router, lead to the shared address. For the administration page, keep using the
   address of the all-in-one container.

- **Who has it** is on the Hosts page. It stays where it is until something changes, so it does not go back by itself.
- **Before an update,** choose **Standby** for the host. The other one takes over at once. Connections that are open at
  that moment, such as downloads and WebSockets, may break. Update it, then choose **Back in service**. F12 refuses to put the last working host of a group on standby.
- **After a crash,** the other host has the address in about 3 seconds.
- Without the all-in-one container the proxy keeps serving, but nobody can change settings or renew certificates.
- Keepalived inside the containers does this with VRRP. The last number of the address is its router ID, which nothing else in the
  network may use. VRRP is not protected: any machine in this network could take the address, as it could with ARP.

Standby also works with a load balancer in front of the hosts that asks port 8183.

### One host tries new settings first

Where a group has at least two working hosts, one of them gets new settings and new firewall rules first. The others keep the old ones
until it has run for 10 seconds without trouble. F12 takes the settings back, and tells you why, if that host

- refuses them, or its proxy stops working,
- goes silent, or
- answers a site with many more server errors than the other hosts at the same time (20 percentage points, from 20 requests on each).

A site with less traffic is not judged by its errors, so look at it yourself after a change. **System > Traffic** sets the time, from 0
to 60 seconds; with 0, the first host only has to accept the settings. Use that to publish a change that is meant to
cause errors. Going back to an earlier version never waits.

### Two control hosts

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

#### Move an existing installation to PostgreSQL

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

#### Settings

| Setting | Purpose |
|---|---|
| `F12_DATABASE_URL` | `postgres://user@host/database`, without a password. Without it, F12 uses SQLite in `/data` |
| `F12_DATABASE_PASSWORD_FILE`, `F12_DATABASE_PASSWORD` | The password. A changed file works at once |
| `F12_SHARED_ADDRESS` | An address that this host shares with another one, for the Hosts page. `share.sh` sets it |
| `F12_NAME` | Name on the Hosts page. Default: the host name |

### Load balancers in front of F12

Every host that carries traffic answers `http://<host>:8183/health`: 200 while it wants traffic, 503 as soon as it is about to
stop, and nothing before it has its settings. Publish the port only to the load balancer. Set `F12_STOP_DELAY` (such as `6s`, at
most `60s`) to the time the load balancer needs to notice; F12 keeps serving that long. The stop timeout of the container must be at least 30 seconds longer.

Without a load balancer, two machines can share one address with Keepalived: see `deploy/enterprise/keepalived`.

### Kubernetes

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

## Proxmox

`deploy/lxc/f12-lxc.sh` creates an unprivileged Debian 13 container and installs F12 in it as a service, without Docker. Run this in the
shell of the Proxmox host (8.4 or newer), as root:

```sh
bash -c "$(curl -fsSL https://github.com/roobir/f12/releases/latest/download/f12-lxc.sh)"
```

The first menu asks what you want to set up:

| Choice | What you get |
|---|---|
| One container | F12 on its own. You can [share an address](#two-containers-with-one-address) with a second one later |
| Pair, first | F12 with a shared address, ready for a second container |
| Pair, second | Only traffic. It joins the first container and takes over when that one fails |
| Settings only | A control host for proxies elsewhere; it carries no traffic |
| Extra proxy | Only traffic, with an address of its own |

Options go behind a name for the script: `bash -c "$(curl ...)" f12-lxc --role proxy`. To read it first, download it with `curl -fsSLO`
and start it with `bash f12-lxc.sh`.

Menus ask what the container should do (everything, settings only, or traffic only with a join code), which storage and network bridge it uses, and
on request everything else, such as a VLAN or a fixed address. `--help` lists the options to run it without menus. It installs nothing on the Proxmox host, and only uses a package
that is signed with the release key.

- **Updates of F12** work from the interface, as in Docker. For a new Envoy, run the script with `update ID`; it interrupts
  traffic for a moment, and goes back if the new version does not start. **Updates of Debian** are yours: `apt full-upgrade`.
- In the container, `f12 reset-password NAME` and the other commands work as root. The log is `journalctl -u f12`.
- **Settings** are in `/etc/f12/f12.env`, the data to back up in `/var/lib/f12`. A Proxmox backup of the container has both, and the
  encryption key too.
- F12 listens on 8080 and 8443 like in every other setup; `f12-ports.service` leads ports 80 and 443 there.

## The attack filter

New sites start **learning**: F12 reports requests that look like an attack under **Attacks**, but blocks nothing. Use
the site for a few days, choose **Allow this** on false alarms, and then set the site to **Blocking**.

An exception covers one rule, one parameter and one path unless you widen it. Events keep the matched text but hide
the values of passwords, tokens and cookies. F12 keeps them for 30 days, at most 50,000 events or 256 MB and 60 a minute
from one visitor, apart from the settings. Auditors and above can read them, because they show visitors' addresses.

### What a blocked visitor sees

A page with a **support ID** and the time, and nothing about the reason. Programs that do not ask for a page get the same as JSON.
Enter the ID under **Attacks > Find a support ID**, or in the search at the top. A letter before the ID says what kept the visitor out:

| Starts with | Kept out by |
|---|---|
| no letter | The attack filter. F12 shows the request and the rules that matched |
| `L-` | The list of CrowdSec |
| `A-` | The allowed networks of a site or rule, or the allowed groups |
| `R-` | A rule of the site that denies the address |
| `T-` | A request limit |

F12 stores only the requests that the attack filter found; for the others the letter is all it knows. Error pages of your apps, gRPC
and the answers of your own scripts stay as they are.

### Request limits

A site can limit how many requests each visitor may send, for example 300 per minute. Visitors over the limit get the
answer 429 until some of the allowance is back, which happens evenly over the time. A rule can have its own limit, such as
10 per minute for a sign-in page.

- A visitor is an IPv4 address, or a /64 network with IPv6. Behind a tunnel or another proxy, add it to the trusted proxies
  first. Otherwise all visitors have the same address and share one allowance.
- Every host counts for itself, and counting starts again when settings are published.

### New rules

**Attacks > Check for new rules** gets newer rules without an update of F12. Only rules signed with F12's release key are
accepted; without internet access, load the file from the releases with **Load from file**. The same address as for
updates is asked, so `F12_UPDATE_SOURCE` works for a mirror too.

1. New rules start a **trial of seven days**. The old rules keep protecting as before, and the new ones only report.
   Rules that come with a new container image get the same trial.
2. The page counts the requests that only the new rules would have blocked. Look at them, and allow false alarms.
3. After seven days the new rules protect. **Use now** does it at once, and **End trial** keeps the old ones.

If your exceptions name a rule that the new version no longer has, F12 waits until you have seen that. The three versions
used before stay available under **Other versions on this host**. A trial takes about twice the processor time and
memory of the filter. Every host fetches the rules from the control host and refuses files that are damaged.

Know its limits:

- It reads the first 128 KB of a body (up to 512 KB with a filter profile). What follows passes unread, unless the
  profile refuses larger bodies.
- It does not read bodies that call themselves an image, video, archive, PDF or gRPC. The sender chooses that name, so
  an app that ignores the content type gets such a body unchecked.
- WebSocket messages and answers from the app are not read.
- Ordinary page requests take under 1 ms longer. A form or JSON of 2 KB takes about 6 to 15 ms of processor time, and
  128 KB of text about 25 ms. Level 4 takes about twice as long.
- The log line "using OWASP CRS" names rules built into a library that F12 does not use. **Attacks** shows the real
  version.

### From learning to blocking

The **learning report** of a site, under **Attacks**, groups what the filter found while it was learning. Tick what is normal for your
site, so that F12 makes an exception for it, and leave the rest to be blocked. **Start blocking** does both, and you publish as
always. The hints beside each finding are only that: look at the examples.

### Hidden steps to another folder

Every site refuses addresses such as `/open/..%2fadmin` with the answer 400, whatever the filter does. They could get past a
rule for `/open`, because some apps decode them after F12 has decided. An encoded slash in a name, such as
`group%2Fproject`, is fine.

## Scripts

A script changes requests and answers in ways that no setting covers, like an iRule on an F5. It is written in Lua, as Envoy
understands it. Create one under **Sites > Scripts** or with **New** on the page of a site: start from a template, and see
beside it what it does to an example while you type. Then choose it on the site and publish.

```lua
function envoy_on_request(h)                       -- before the app gets the request
  if h:headers():get(":path") == "/robots.txt" then
    h:respond({ [":status"] = "200" }, "User-agent: *\nDisallow: /\n")
  end
end

function envoy_on_response(h)                      -- before the visitor gets the answer
  h:headers():remove("server")
end
```

- A site runs up to five scripts, in the order you choose. They run after the request limits, the attack filter and the
  sign-in, so a script cannot let anybody in.
- A script cannot open files, start programs or call other systems. It is stopped when it runs for too long. It is
  still a program in the path of every request: only operators can write one, and they should know what it does.
- If a script fails, the request goes on without it, unless **Refuse the request if the script fails** is on. The event log
  then shows `SCRIPT_FAILED`, and the container log names the script and the line.
- A trial has no request body. `h:body()` and similar calls only work with real traffic.

## Certificates

F12 orders and renews certificates from Let's Encrypt by itself, as soon as it can create records at your DNS provider.

- **Domains at several DNS services:** the first provider looks after all domains. **Add provider for a domain** names others,
  for example `example.org` at deSEC. The most specific domain wins, one certificate can have names from several of
  them, and renewals choose in the same way.
- **Your own authority:** **Create request (CSR)** makes a key, which never leaves F12, and a request to hand over. Load the
  signed certificate there when it arrives. Before it ends, F12 reminds you to ask for the next one.
- **Kind of key:** ECDSA P-256 unless you choose ECDSA P-384 or RSA 2048, 3072 or 4096, for orders and for requests.
  Renewals make a new key of the same kind. To change the kind, order the names again and delete the old certificate.

## Colours

Below the menu everyone can choose their colours: deep slate (the default), black, light, dark green or dark blue. The browser remembers it.
Whatever is normal stays grey. Amber needs a look, red is broken.

## Sign-in for administrators

**Users > Sign in with a provider** lets people use the account they already have. Create a client at the provider with the
redirect address that F12 shows, `https://<F12>:8181/api/v1/session/callback`, and say which group gets which role.

- The groups count at every sign-in; with several, the highest role wins, and without any nobody gets in. A session ends after
  four hours.
- One administrator with a password always remains, for the day the provider is away. Exports and other actions that ask for
  the password need such an account.

## Health and events

The dashboard shows processor, memory and disk, whether F12 can save, and what needs attention. **Operations > Event log** keeps
when each problem began and ended. The same lines go to the container log, so a log collector can already forward them to
syslog. F12 does not send syslog itself yet.

| Code | Meaning |
|---|---|
| `HOST_JOINED`, `HOST_REMOVED` | News about hosts, with severity `info`; these are no problems |
| `ENGINE_DOWN`, `HOST_LOST`, `HOST_FAILED` | A proxy does not run, or a host is away or refused settings |
| `SITE_DOWN`, `SERVER_DOWN`, `ERROR_RATE_HIGH` | No server of a site answers, one server does not, or 5% of requests fail |
| `ATTACK_WAVE`, `CROWDSEC_LOST` | Many attacks on a site within five minutes; no news from CrowdSec |
| `SCRIPT_FAILED`, `CONFIG_PROBLEM` | A script fails on some requests; the live settings have a problem |
| `CERT_EXPIRING`, `CERT_FAILED` | A certificate ends soon, or could not be ordered |
| `DISK_LOW`, `MEMORY_HIGH`, `CPU_HIGH`, `DATABASE_FAILED` | F12 itself is in trouble |

## Sign-in for visitors

A site can ask visitors to sign in before they reach the app, with any provider that speaks OpenID Connect, such as
Radish, Keycloak or Entra ID. This also protects apps that have no sign-in of their own.

1. **Sign-in providers > Add**: enter the address of the provider and choose **Look up**.
2. Create a client for F12 at the provider: a web application with a client secret. Enter its ID and secret in F12.
3. Choose the provider under **Sign-in** of a site, and the groups that may enter. Allow the redirect URI that F12 shows
   there at the provider. It is `https://` and the name of the site, followed by `/.f12/callback`.
4. Publish. Visitors sign out at `/.f12/sign-out` of the site.

The app gets the headers `X-Auth-Request-User` (the permanent ID), `X-Auth-Request-Preferred-Username`,
`X-Auth-Request-Email` and `X-Auth-Request-Groups` (a JSON list). F12 removes them, and the usual names that other
proxies use for them, from what visitors send. The app must only be reachable through F12, or anyone could send them.

Good to know:

- **Programs that cannot sign in**, such as webhooks and phone apps, need a rule with **Open without sign-in**. The app has
  to check these requests itself.
- **A session** lasts as long as the access token of the provider, often an hour. Then the provider decides again, with the
  groups of that moment, usually without asking anything. Blocking somebody at the provider takes effect by then.
- **If the provider is away**, nobody new gets in, and existing sessions work for about ten minutes. It also takes up to ten
  minutes until F12 knows a new signing key.
- The groups must be in the **ID token**. If they are not, set up a groups claim at the provider.
- Sites with sign-in are never served over plain HTTP. Scripts without a session get the answer 401, not the sign-in page.
- F12 never shows a client secret again, and only sends it to the token address it was entered for.

In **Radish**, choose the type "Other OIDC application". Radish also decides itself who may use an application, so add a
policy for F12 with a result that allows it.

## Blocking known attackers

[CrowdSec](https://www.crowdsec.net) collects addresses that attack others and shares them as a list. F12 follows that
list and answers those addresses with "access denied" on every site, before anything else looks at the request.

1. Run CrowdSec somewhere F12 can reach. `deploy/stack` has it as an option:
   `docker compose --profile crowdsec up -d`.
2. Create a key: `docker compose exec crowdsec cscli bouncers add f12`. Every F12 needs its own, because CrowdSec
   remembers by key what it has told.
3. Open **CrowdSec**, enter the address (`http://crowdsec:8080` in the same compose project) and the key, and choose
   **Test connection**.
4. Start with **Watching** to see how many requests would be blocked, then change to **Blocking**. Publish each time.

Good to know:

- **If CrowdSec is away**, sites stay open. Known blocks stay until they end, and F12 shows a warning after a minute.
- **Every host blocks for itself**, also while the control host is away or F12 restarts. Only the control host talks to
  CrowdSec.
- **Private networks are never blocked** unless you change **Never block**. A site can let listed addresses in under
  **Access**.
- **Behind another proxy**, such as a Cloudflare Tunnel, enter its network under **Trusted proxies** on the System page.
  Otherwise all visitors have the address of that proxy, and nobody is blocked.
- Only bans of addresses and networks count, up to 200,000. F12 cannot show a captcha and does not know countries.
- Sites of the type TCP or TLS passthrough are not covered.
- Turning CrowdSec on or off ends long connections, such as WebSockets, after a short while. Apps connect again by
  themselves. Changing from watching to blocking does not do this.
- F12 does not send CrowdSec what it sees, so CrowdSec cannot find new attackers in the traffic of your sites yet.

## Move or copy an installation

**System > Export** makes one encrypted file with the sites and other settings, the certificates with their keys,
client secrets of sign-in providers and the DNS account. **System > Import** on another F12 shows what is in it and loads it as a draft, which goes live when
you publish it. Users, hosts and the history stay behind. Nobody can open the file without its passphrase.

- Certificates and a DNS account that already exist there always stay; F12 lists what it left out.
- **A copy for testing** starts with every pool member switched off and never renews certificates. Health checks still
  reach the servers, so remove the monitors or keep the copy on a separate network if that matters.

Without a browser:

```sh
docker compose exec f12 f12 bundle export -out /data/f12.bundle   # asks for a passphrase
docker compose cp f12:/data/f12.bundle .                          # then delete it from /data
docker compose exec f12 f12 bundle import -replace /data/f12.bundle
```

## Work on it

Needs Go 1.27.5 and Node.js 24. Tests that need more are skipped unless you point to it:

```sh
(cd web && npm ci && npm test && npm run build)              # the interface; build it before Go
go test -tags no_fs_access ./cmd/... ./internal/...          # unit tests
F12_ENVOY=/path/to/envoy go test -tags no_fs_access ./test/e2e   # against a real Envoy 1.40.2
scripts/fetch-rules.sh /tmp/crs /tmp/crs-tests               # with F12_RULES=/tmp/crs: the attack filter's tests
scripts/build-module.sh /tmp/modules                         # with F12_MODULES=/tmp/modules: also inside Envoy
F12_PEBBLE=/path/to/bin go test ./internal/acme              # a real ACME order
test/upgrade/run.sh                                          # updates a real container under load (Docker)
demo/start.sh                                                # F12 with invented apps and visitors, as in the tour
golangci-lint run ./...
```

| Path | Contents |
|---|---|
| `cmd/` | `f12` (server), `f12-launcher` (PID 1), `f12-release` (offline signing tool) |
| `internal/` | One package per job; each starts with a comment that says which |
| `web/` | The interface: React, Tailwind and Radix, embedded in the `f12` binary |
| `plugins/` | Code that runs inside Envoy |
| `deploy/` | Dockerfile and compose files |
| `demo/` | The world of the tour, and the recorder of its animations (`npm ci && npm run record`) |
| `docs/` | [Design](docs/phase-0-design.md), [releasing](docs/releasing.md) |

F12 is written in Go, because Coraza and the mature Envoy control-plane library exist only there. Its images have glibc,
because Envoy needs it.

## License

[MIT](LICENSE). F12 contains Envoy, Coraza and other software with licences of their own: see [the notices](THIRD_PARTY_NOTICES.txt).
