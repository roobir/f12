# Running F12

Settings of the container, certificates, scripts, events and moving an installation.

## Settings of the container

All are optional.

| Setting | Purpose |
|---|---|
| `F12_ENCRYPTION_KEY_FILE` | File with your own key (`openssl rand -base64 32`). Default: generated in `/data/secrets.key` |
| `F12_DISABLE_SELF_UPDATE=true` | Only update by replacing the image |
| `F12_UPDATE_SOURCE` | Address of a release list on an internal mirror |

**Back up `/data`**: it holds the configuration, the certificates and, by default, the encryption key.

Locked out? `docker compose exec f12 f12 reset-password NAME` prints a temporary password and turns one-time codes off for that user.

To build the image yourself: `docker build -f deploy/docker/Dockerfile --target aio -t ghcr.io/roobir/f12-aio:0.1 .`

## What it connects to

There is no telemetry, no account and no licence check. F12 connects to these by itself:

| To | Why | How to stop it |
|---|---|---|
| `api.github.com`, `github.com` | once a day: new versions of F12, its rules and virtual patches. It never sends anything about your installation | **System**, *Look for new versions once a day*; or your own `F12_UPDATE_SOURCE` |
| Debian's servers, on Proxmox only | security fixes at night | automatic updates of Debian under **System** |
| your servers | whether they work | the health check of the pool |

These only if you set them up: Let's Encrypt and your DNS provider for certificates, CrowdSec, an identity provider for sign-in, and syslog. Like every server, they see the public address of your line.

## Certificates

F12 orders and renews certificates from Let's Encrypt by itself, as soon as it can create records at your DNS provider.

- **Domains at several DNS services:** the first provider looks after all domains. **Add provider for a domain** names others,
  for example `example.org` at deSEC. The most specific domain wins, one certificate can have names from several of
  them, and renewals choose in the same way.
- **Your own authority:** **Create request (CSR)** makes a key, which never leaves F12, and a request to hand over. Load the
  signed certificate there when it arrives. Before it ends, F12 reminds you to ask for the next one.
- **Kind of key:** ECDSA P-256 unless you choose ECDSA P-384 or RSA 2048, 3072 or 4096, for orders and for requests.
  Renewals make a new key of the same kind. To change the kind, order the names again and delete the old certificate.
- **View** shows what is in a certificate, which sites it fits, and what visitors really get from each host.

### Without a public authority

For names inside your network, **Certificates > Own authority** makes a small authority of your own. Download its certificate
and trust it once on each device; the page has the steps. After that its sites work without a warning, and F12 renews their
certificates after 60 of 90 days.

- It is **not for public sites**: other people's devices do not know it.
- It can only sign for the domains and networks that you enter. This limit is part of its certificate, so devices refuse
  everything else, even if someone steals the key. Changing the domains makes a new authority, which every device has to trust again.
- Its key stays in the database, encrypted, and only leaves it in the encrypted export. It is not the authority by which F12
  hosts know each other.
- A **self-signed** certificate needs no authority, but every browser warns.
- Browsers send no name when someone opens an IP address, so F12 then shows the oldest certificate. For a site that people
  open by its address, a name is the better choice.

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
- Take care with patterns on what visitors send. One like `([^,]+)%s*$` tries every way to split a long header, which takes seconds and holds up
  other visitors. The limit on the running time does not see it. Begin patterns with `^`, and do not let two parts match the same characters
- A script cannot open files, start programs or call other systems. It is stopped when it runs for too long. It is
  still a program in the path of every request: only operators can write one, and they should know what it does.
- If a script fails, the request goes on without it, unless **Refuse the request if the script fails** is on. The event log
  then shows `SCRIPT_FAILED`, and the container log names the script and the line.
- A trial has no request body. `h:body()` and similar calls only work with real traffic.

## Host rewrites

A rewrite shows the app another hostname than the visitor used, and changes redirects and cookies back. A rewrite with a wildcard, such as
`*.example.com` to `*.internal.example`, does that for every name below it. So if the app sends visitors to another app below
`internal.example`, that redirect is changed as well, and F12 needs a site for its new name.

## Visitors who stay on one server

Some apps keep a session in the memory of one server. **Persistence** of a pool then sends each visitor back to the same one.

| Choice | What to know |
|---|---|
| Cookie | Holds the address and port of the server, readable for everybody. Visitors can change it to another server of the same pool, also a standby or draining one, but to no other |
| Encrypted cookie | Hides the address. A cookie that was changed or made up does not count. A copied cookie still works, as it only chooses a server and signs nobody in |
| Client address, request header | Need no cookie, but Ring hash or Maglev. Visitors behind one shared address all get the same server |

Changing between the two cookies is safe, but visitors can get another server once, and may have to sign in to the app again. The key is made by
F12, is the same on all hosts and is not part of an export. An installation that was moved with an export makes a new one.

- Choose a cookie name that the app itself does not use
- Pools of one site that have the same servers can share a cookie name. Pools with different servers need a name each, or visitors lose their
  server whenever they change from one pool to the other
- While a rule sends a share of the requests to a canary pool, visitors change between the pools and do not stay on one server
- An encrypted cookie without a lifetime is the same for all visitors of a server. Somebody who collects them can count the servers, but not
  find their addresses. The app itself gets the cookie opened, so a page that prints its cookies shows the address
- F12 before 0.1.9 does not know the encrypted cookie. After a way back it uses the ordinary one, and refuses to save such a pool until you choose
  its persistence again. It cannot import an export with such a pool either

## Health checks

A monitor asks every server of a pool regularly. **Try it now** on its page asks once and shows the answer, before visitors depend on it.

- An empty Host header asks for the name of the first site that uses the pool, after its host rewrite. Without such a site it is the
  address of the server.
- Choose a page that answers without a sign-in and says whether the app works, such as `/status.php` of Nextcloud. A check that only
  connects notices a server that is off, but not an app that only gives errors.
- When a check fails, the pool, the site and the event log say why. The reason can arrive ten seconds after the failure.
- With several hosts, each one asks on its own. If only one cannot reach a server, F12 names it: often a firewall is in between.

## Health

The dashboard shows processor, memory and disk, whether F12 can save, and what needs attention. **Operations > Event log** keeps
when each problem began and ended, and news: what changed without being a problem. It keeps 5,000 of each, for 180 days. The same lines go to the container log.

## Figures over time

F12 measures every second while somebody looks, and every five seconds otherwise. It keeps the averages: one for each minute of the last 7 days, and one for each quarter of an hour of the last 90 days.
The charts on the dashboard and of each site show them, and **Operations > Container** does the same for the hosts: processes, network and disk.
They are in `history.db` in the data directory, or in PostgreSQL if F12 uses it. If the file is damaged, F12 puts it aside and begins a new one.
Traffic does not depend on it.

To keep figures longer, let Prometheus or VictoriaMetrics read `/metrics` on the administration port. An administrator turns this on under
**Operations > Container** and gets a token once, together with the settings for Prometheus. The token opens nothing but `/metrics`. If the
administration page has a certificate that Prometheus does not know, add it as `ca_file` under `tls_config`. Counters begin at zero when F12 starts,
which `rate()` in Prometheus expects.

## Events

| Code | Meaning |
|---|---|
| `ENGINE_DOWN`, `HOST_LOST`, `HOST_FAILED` | A proxy does not run, or a host is away or refused settings |
| `SITE_DOWN`, `SERVER_DOWN`, `ERROR_RATE_HIGH` | No server of a site answers, one server does not, or 5% of requests fail |
| `ATTACK_WAVE` | Many attacks on a site within five minutes |
| `SYSLOG_FAILED` | Messages for the syslog server have been waiting for more than half a minute |
| `CROWDSEC_LOST`, `CROWDSEC_EMPTY` | No news from CrowdSec; it answers, but has had no address to block for a day |
| `SCRIPT_FAILED`, `CONFIG_PROBLEM` | A script fails on some requests; the live settings have a problem |
| `CERT_EXPIRING`, `CERT_FAILED` | A certificate ends soon, or could not be ordered |
| `SYSTEM_UPDATES` | Debian below F12 has security fixes that wait to be installed, see [Proxmox](proxmox.md#updates-of-debian) |
| `DNS_OPTION` | This host uses the DNS option `no-aaaa`, with which a DNS answer can reach a flaw in Debian's C library. Remove it from `/etc/resolv.conf` |
| `DISK_LOW`, `MEMORY_HIGH`, `CPU_HIGH`, `DATABASE_FAILED` | F12 itself is in trouble |

News has the severity `info`:

| Code | Meaning |
|---|---|
| `F12_NEW_VERSION`, `F12_UPDATE_BEGAN` | A new version is available; one is being installed, and where the copy of the database is |
| `F12_STARTED`, `F12_UPDATED`, `F12_UPDATE_KEPT`, `F12_UPDATE_UNDONE` | F12 started, has another version, and how the trial of an update ended |
| `HOST_JOINED`, `HOST_REMOVED`, `HOST_RESTARTED`, `HOST_UPDATED` | Hosts come, go, restart and get another version |
| `HOST_UPDATE_FAILED` | A host did not get the version of the control host |
| `HOST_ACTIVE`, `HOST_HOLDS_ADDRESS` | A host took over a shared address; it had one when F12 first looked |
| `HOST_OUT_OF_SERVICE`, `HOST_BACK_IN_SERVICE` | Somebody took a host out of service, or back |
| `SETTINGS_PUBLISHED`, `SETTINGS_REFUSED` | New settings are live; a proxy refused them, or they failed on the first host |
| `SITE_FILTER_CHANGED` | A site blocks attacks, only learns, or has no filter any more |
| `CERT_ADDED`, `CERT_RENEWED`, `CERT_DELETED` | Certificates |
| `RULES_ON_TRIAL`, `RULES_IN_USE`, `RULES_DISCARDED` | Rules of the attack filter |
| `CROWDSEC_ON`, `CROWDSEC_OFF`, `EXPORT_MADE` | CrowdSec was turned on or off; somebody exported the settings |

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

## Colours

Below the menu everyone can choose their colours: deep slate (the default), black, light, dark green or dark blue. The browser remembers it.
Whatever is normal stays grey. Amber needs a look, red is broken.
