# Changelog

All notable changes to F12. The format follows [Keep a Changelog](https://keepachangelog.com) and
the versions follow [SemVer](https://semver.org).

## [Unreleased]

## [0.1.11] - 2027-01-01

**Security fixes from a second review of all of F12.** Install it soon if you use virtual patches to block, or the full filter in front of PHP apps.
**System > Check for updates** does it without interrupting traffic.

### Security
- A virtual patch that blocks could miss the same attack in another kind of body: as JSON instead of a form or the other way round, in a body without
  a type, packed, or as a picture, or in the address instead of a form. This concerned sites that are learning or have only patches
- The full filter let a PHP object pass inside JSON that was sent as plain text. As JSON, it was stopped
- Six patches know more ways to write the attack: those for Spring4Shell, Confluence (CVE-2023-22527), ShareFile, GitLab (CVE-2023-7028),
  Laravel (CVE-2026-114509) and the router TP-Link Archer AX21. The patch for GitLab's CVE-2026-85706 also looks into JSON
- A CrowdSec server that was taken over, or a mistake there, could close your sites to half of the internet with one entry. F12 now leaves out
  networks larger than `/8` (`/16` for IPv6), and blocks at most a quarter of all addresses. The CrowdSec page says so
- Another host of yours that was taken over could fill the memory of the control host with many reports at the same time. Now it has to wait

### Added
- A warning, `DNS_OPTION`, when this computer uses the DNS option `no-aaaa`. With it, a DNS answer can reach a known flaw in Debian's C library

### Changed
- The patch for Langflow's CVE-2025-34291 only watches now, unless you choose **Block** for that patch itself. It cannot tell Langflow's own pages from
  others, so it ended the sessions of ordinary users. **If you chose Block for it, change that**
- The patch for CVE-2023-33617 has its right name, Parks Fiberlink 210. It said Confluence
- The published images are scanned for known flaws every day
- The dialog **Allow this** says that the exception counts once you publish it, and **Allow plain HTTP** cannot be switched while a site has sign-in

### Fixed
- When the proxy refused the first settings after a start of F12, publishing the same settings again looked like a success

### Known limits
- The two of 0.1.10 remain: many large forms at once keep the processor busy with the full filter, which 0.2.0 is to make cheaper, and Debian 13 has no
  fix for its C library yet

## [0.1.10] - 2027-01-01

**Security fixes from a review of all of F12.** Install it soon if you use virtual patches to block, above all on sites that are learning or
have only patches. **System > Check for updates** does it without interrupting traffic.

### Security
- A virtual patch that blocks could miss an attack in JSON that did not say it was JSON, or that started with a comment or a byte order mark.
  This concerned sites that are learning or have only patches. Now a patch also refuses a body that it cannot check, at the address that it protects
- Another host of yours that was taken over could fill the memory and the disk of the control host with sites and processes that do not exist.
  They are dropped now
- A CrowdSec server that was taken over could do the same with an endless list. F12 now takes at most 300,000 decisions, and says if there are more
- F12 refuses a sign-in provider that names addresses without `https://`. This was already so for sites, but not for administrators
- The form for the sign-in of administrators shows the client ID, the field with the groups and the CA of a provider, because operators can edit them

### Known limits
- The full attack filter needs more time the more fields a form or JSON has, so many large ones at once can keep the processor busy. Earlier versions
  do this too. Set a request limit for addresses that take forms or JSON; the guide says more. Version 0.2.0 is to make this cheaper
- The images have 11 known flaws in Debian's C library, for which Debian 13 has no fix yet. F12 was checked against each one: with its own settings,
  none can be used through it. One of them needs the DNS option `no-aaaa` on the computer, so leave that off

## [0.1.9] - 2027-01-01

**Security fixes: single requests could hold up the proxy.** Install it soon from **System > Check for updates**, without interrupting
traffic, above all if a site has sign-in or shows the app another hostname. It also brings encrypted cookies for visitors who stay on one server.

### Security
- One request with a very long cookie header could hold up a part of the proxy for seconds, on sites with sign-in. On open paths of such a
  site it needed no sign-in
- The same was possible with a long `Origin` or `Referer` header, on sites that show the app another hostname and change these headers
- The ready-made script *Tell the app who visits* had this fault as well, behind a proxy that you trust. **Scripts that you made from it keep the
  fault:** create them again from the template
- The images were scanned again. What is left is in Debian's C library and has no fix in Debian 13 yet. Debian rates the older ones as minor and has
  not rated the four of 2026

### Added
- **Encrypted cookie** as a way to keep a visitor on one server, beside the ordinary cookie. The ordinary one holds the address and port of the
  server, which everybody can read and change to another server of the pool. The encrypted one hides the address, and a changed cookie does not
  count. Choose it under **Persistence** of a pool. Pools that use a cookie now keep the ordinary one. After a change, visitors can get another server once

## [0.1.8] - 2026-12-30

**The licences of everything in F12, complete.** Nothing changes for your sites. Install it from **System > Check for updates**, without
interrupting traffic. It is not urgent. The complete notices are a file of the image and of the package for Proxmox, so they come with those.

### Changed
- The notices also name the software inside Envoy, with its licences. Envoy's image does not bring them
- Files with virtual patches bring the licence of the CrowdSec Hub, where the rules come from
- The guide says what F12 connects to, and how to stop it. There is no telemetry
- A new dependency under a licence that was not allowed before stops the tests

### Fixed
- The charts on the page of a site no longer touch the list of hosts below them

## [0.1.7] - 2026-12-30

**See what F12 does, and what it did.** Install it from **System > Check for updates**, without interrupting traffic. Update the other
hosts too, under **System > Versions of the hosts**: their charts and figures need 0.1.7.

### Added
- **Twelve more DNS providers** for certificates: Akamai Edge DNS, Amazon Route 53, Azure DNS, Gandi, GoDaddy, Google Cloud DNS, Hetzner, Infoblox,
  IONOS, Namecheap, OVHcloud and Porkbun. They were tested without an account at these services; please report what does not work
- **History:** the charts of the dashboard and of each site go back an hour, a day, a week or 90 days. F12 keeps a figure for every minute of the
  last week, and for every quarter of an hour of the last 90 days
- **Operations > Container:** what F12 needs on each host, now and over time: processor and memory of the proxy, F12 and the launcher, network,
  open connections, and what fills the disk
- **Figures for Prometheus, VictoriaMetrics and Grafana** at `/metrics`, with a token that opens nothing else. It is off until you turn it on
- **Protection > Overview:** what each layer is for, in the order in which a request passes them, which of them each site has, and what
  would help it next. The section opens with it
- **The way of a request:** every site shows as a picture what a request passes until it reaches a server, which servers work and which wait as
  standby. A click on a box explains it and leads to its setting
- **Lists of endpoints are easier to look after:** sort and filter them, select several to change or remove, duplicate one, and undo a removal.
  **Compare with OpenAPI** shows what a newer description adds, changes and no longer has, and takes over what you select. Descriptions can be pasted
- **One switch for tracking parameters** that other sites add to links, such as `utm_source`, `fbclid`, `gclid` and `trk`. It is on for new lists,
  and off for those that you have

### Changed
- **Charts show the last five minutes at once.** F12 now measures all the time, and no longer only while a page is open
- **F12 needs much less memory:** about 70 MB instead of 210 MB after installing it, and about 120 MB less with ten sites. The launcher took as
  much as F12 itself, and a test hash at every start took 64 MB twice. **System > Check for updates** does not replace the launcher, so all of this
  needs the new container image, or on Proxmox `f12-lxc.sh update ID`; both interrupt traffic for a moment
- Virtual patches can be off for all sites and on for single ones. **If you had turned new patches off and chose Block or Watch on a site, that site
  now does what you chose.** The page lists the sites with their choices
- Orders of certificates wait longer where a DNS service needs more than ten minutes to show new records
- `f12-lxc.sh` looks at the F12 containers of the Proxmox host first. If one has an older F12, or still has the programs that new containers do
  not, it says so and offers to refresh it before anything else

## [0.1.6] - 2026-12-29

**Say what an app answers to, and refuse everything else.** Install it from **System > Check for updates**, without interrupting traffic.
Update the other hosts too, under **System > Versions of the hosts**: lists of endpoints need 0.1.6 on all of them.

### Added
- **Protection > Endpoints:** lists of the addresses that an app answers to, with methods, parameters, types and sizes of content, and JSON schemas.
  A site with a list reports or refuses everything else, in addition to the attack filter. Each endpoint can learn first
- **Import OpenAPI:** makes such a list from the description of an API (OpenAPI 3 or Swagger 2, JSON or YAML)
- **Suggest endpoints from traffic:** F12 proposes a list from what people use, from networks that you choose. It writes down names, lengths and
  types, never a value
- Ready-made lists for the eleven built-in apps, to copy and complete
- **Attacks in base64:** F12 looks inside values that are readable text in base64. It only reports them until you choose otherwise in the filter profile
- Twelve rules of F12's own, for attacks that level 1 of the Core Rule Set does not know: commands for mail servers, changed searches in
  a directory, templates, databases without SQL, and commands and SQL in headers of an app. They refuse at every level, and exceptions work for them
- `f12-lxc.sh refresh ID` brings an older Proxmox container to what a new one is, and goes back if a site stops answering: to a
  snapshot, or to a backup where the storage has no snapshots. **System >
  Base system** says which containers need it
- `f12 sites` asks every site through the proxy of this host, and prints the status of each

### Changed
- The sign-in page shows what F12 does: traffic comes in, some of it ends at the logo, and the rest goes on to the servers

## [0.1.5] - 2026-12-29

**Virtual patches against known vulnerabilities, apps of your own, and updates of Debian.** Install it from **System > Check for updates**,
without interrupting traffic. Update the other hosts too, under **System > Versions of the hosts**. On Proxmox, run `f12-lxc.sh update ID`
once per container as well, so that F12 can look after Debian there; that interrupts traffic for a moment.

### Added
- **Virtual patches:** 235 known attacks, 230 of them on a vulnerability with a CVE number, in WordPress, Confluence, network devices, home
  apps, AI servers and more. Each one watches, blocks or is off, and shows how often it matched. All of them only watch until you
  choose. New ones arrive without an update of F12. Most come from the CrowdSec hub; CrowdSec itself is not needed
- **Protection > Apps:** nine more apps besides Nextcloud and Git, among them WordPress, Grafana, Home Assistant, Proxmox, n8n and AI
  chats. Add your own, or copy a built-in one and change it
- **System > Base system:** which updates Debian has on each host, with security fixes marked. Install them in a window that shows the
  progress, or let security fixes install themselves every night. The event log says when some are waiting (`SYSTEM_UPDATES`)
- **Virtual patches** on the page of a site: block, watch or off there, whatever they do on all other sites
- `f12-lxc.sh harden ID` removes from an older Proxmox container what F12 does not need. It also removes programs that you installed there

### Changed
- New Proxmox containers have no SSH server, mail server or Python any more: 118 instead of 249 packages, and only the ports of F12 are open.
  They install security fixes every night. `pct enter ID` on the Proxmox host still opens a shell
- In a Proxmox container, the F12 service cannot start a shell or any other program, and can do less in the system
- Wrong passwords count per network (/64) with IPv6. One line has countless addresses, each with attempts of its own until now

### Fixed
- **A rule that denies a path, admits only some networks or limits requests could be avoided** with another spelling that many apps read as the
  same, such as `//admin`, `/admin%2Fusers`, `/;/admin` or `/Admin`. Update if you protect a path in this way. Rules with a regular expression
  do what they say, as before, so check those yourself
- **The attack filter did not read bodies that call themselves plain text** (`text/plain`) or lines of JSON
  (`application/x-ndjson`). An attack in JSON passed that way, and some apps read it all the same. Text about code can now be blocked like in a
  form, and text with more than 1000 `&` too. If a site gets such text, look under **Attacks** after the update
- Visitors could send `Forwarded`, `Remote-User`, `X-Original-URL` and similar headers, in which some apps believe a proxy. F12 removes them now
  on every site. If an app needs one, set it in a rule or a script. **Another proxy in front of F12 that signs people in** cannot pass on
  their names in such headers any more
- F12 only saw the latest 100 releases, so many releases of rules could have hidden a new version

## [0.1.4] - 2026-12-28

**Health checks that explain themselves, a filter that knows Nextcloud and Git, and whom CrowdSec kept out.** Install it from
**System > Check for updates**. Sites keep working. If CrowdSec is on, connections that stay open, such as WebSockets and long downloads,
are cut once shortly after the update. The page can show an error (503) one last time while F12 restarts; load it again after a
moment. Update the other hosts too, under **System > Versions of the hosts**: older ones do not report whom CrowdSec kept out.

### Added
- When a health check fails, F12 says why: "it answered 400 instead of 200-399", "no connection" or "no answer within 3 s", and with
  several hosts which of them cannot reach the server
- **Try it now** at a health monitor asks the servers of a pool once, before anything is saved or published. New monitors can start
  from a template, such as Nextcloud
- **Who CrowdSec kept out:** the CrowdSec page lists each address with its site, the number of requests and why it is listed, also while F12
  is only watching. Open a line for the last requests, let an address in with one click, or ask whether an address is listed. Support IDs
  with `L-` lead there, the dashboard and each site show the number, and the syslog export names CrowdSec
- **App** in the attack filter of a site: Nextcloud or WebDAV, or Git. It allows synchronising, push and pull, which look like attacks.
  The files and the code that they carry are not searched, everything else still is

### Changed
- An HTTP monitor without a Host header asks for the name of the site that uses the pool, after its host rewrite. It asked for F12's
  internal name of the pool, which apps such as Nextcloud refuse. **Look at your monitors after the update** if an app expects no
  name of its own; a name that you entered stays as it is. HTTPS servers get the same name for the certificate

### Fixed
- A repaired site stayed red for up to ten minutes if nobody visited it. Now it is green as soon as its servers are back, or when
  its settings changed. An error that is just over says so
- While F12 downloaded a new version or asked for one, the pages of the interface waited for that to finish
- With the long list of CrowdSec, every host sorted all of it again every ten seconds. Now it does so when the list changes
- Load balancers that ask for `/health` on port 8183 with HTTP/1.0, as HAProxy does by default, got an error and took every host for
  dead
- After **Install**, the System page says so if the new version was undone, instead of waiting for it
- After **Install** on the System page, the page could say "F12 gave an unexpected answer (503)" and offer the same version again,
  although the update worked. This helps from the update after this one, since the page of the old version is the one that shows

## [0.1.3] - 2026-12-26

**Certificates with a chain can be viewed and imported again.** In 0.1.2, the window stayed empty. Install it from
**System > Check for updates**, without interrupting traffic. Hosts that only carry traffic and have 0.1.2 get it from their control
host, under **System > Versions of the hosts**. From 0.1.0, it needs the new image or `f12-lxc.sh update ID`.

### Fixed
- **View** on a certificate with a chain, such as every one from Let's Encrypt, left the window empty. The same happened when looking
  at one before an import
- A page with a fault says so, and leaves the menu and the other pages alone

## [0.1.2] - 2026-12-26

**Certificates without a public authority, a test of the filter for every site, syslog, and a new dashboard.** Install it from
**System > Check for updates**, without interrupting traffic. Hosts that only carry traffic need the new image or `f12-lxc.sh update ID`
this once; from the next version on, their control host updates them.

### Added
- Certificates without a public authority: F12's own small authority for the domains that you enter, which your devices trust
  once, and self-signed certificates. Both also for IP addresses
- **View** on every certificate: names, issuer, dates, serial number, fingerprint and chain, the sites that it fits, and what
  visitors really get from each host. The same view before an import
- **Test the filter** sends about 200 known attacks and ordinary requests through the filter of a site, without its app: what is
  stopped, what your exceptions let through, and what another level would change. Also for all sites at once, and to print.
  The same test of F12 itself is in `docs/filter-test.md`, beside the figures of an independent tool
- Every site shows its own attacks: how many, the rules that found the most, and the last ten with **Allow this**
- **News in the event log:** updates and how they went, hosts that take over, leave or return, published settings, sites that start to
  block, certificates and rules. Problems and news are filtered and kept apart. A host says since when it is active
- F12 looks for a new version once a day, and says so on the dashboard and in the event log, also when it closes a security
  problem. It never installs one by itself, and the look can be turned off under **System**
- A copy of the database before every update from the System page, which also says how the last update went
- Hosts that only carry traffic can take an update from their control host, under **System > Versions of the hosts**. They check the
  signature themselves and take turns. It works for the version after this one, because both sides need it
- **Syslog export** to a log server or SIEM over UDP, TCP or TLS, as RFC 5424 or JSON: the event log, attacks, the audit log and,
  if you want, every request. An outage loses nothing that is stored, and shows up as a problem. See `docs/syslog.md`
- **Traffic now** under **Hosts**: a moving picture of the way from visitors to sites, which shows who carries the traffic and who
  waits, also during a failover
- An event when CrowdSec has had no address to block for a day
- `f12 setup-code` shows the code for the first sign-in, and the log has it on a line of its own
- Pages for the look of the interface and about F12, open to everyone

### Changed
- A site is no longer called healthy when nobody checks it. New pools get a simple check, and one click adds it to the others.
  A site whose visitors only get errors counts as down, also without a check
- **Check for updates** really asks again, at most once a minute, and says when it last did
- The dashboard says first what needs you, then the figures. All sites are in one line that opens to a tile for each
- With separate hosts, the dashboard no longer shows zeros and "down" for the first seconds after it is opened
- An update whose answer got lost on the way is no longer shown as an error: the page waits for the new version. What a version
  brings is shown with headings and lists
- A host that is back disappears from the dashboard at once, and not a minute later
- Lines of the event log in the container log say `event=SITE_DOWN` instead of `code=SITE_DOWN`: only the setup code is called code
- Hosts, Attacks and System are tidier, and the sidebar never scrolls sideways

## [0.1.1] - 2026-12-26

**A security update of the attack filter. Install it soon.** The step from Coraza 3.8.1 to 3.9.0 closes 117 vulnerabilities, five of them high: 99 in 3.8.2 and 18 in 3.9.0. Many let a request
hide an attack from the filter; others cost much processor time.

**Check for updates cannot install this version,** because the filter is part of the proxy itself. Use the new image, or
`f12-lxc.sh update ID` on Proxmox; the README has the commands. It interrupts the traffic of that host for a moment. Settings and data stay.

### Security
- Coraza 3.9.0 instead of 3.8.1
- Patterns of rules now see every value byte by byte, also short ones. A few letters that are not Latin could hide an attack
- A vertical tab counts as a space, and `^` and `$` are the ends of the whole value, not of a line
- JSON and XML are also recognised behind a space that is not ASCII, and two more ways to hide the name of an uploaded file are refused

### Added
- The Proxmox script asks for the DNS servers of a container with a fixed address, and shows them before it creates
  anything. Until now, the container silently got those of the Proxmox host. Also as `--dns` and `--search-domain`

### Fixed
- On Proxmox, a pair stopped noticing a problem of F12 after its second update: the shared address no longer moved, also not with **Standby**.
  Installing this version repairs it

### Changed
- The filter is stricter with forms, uploads and XML that programs could read in different ways, so look at **Attacks** in the days after
  the update. XML with more than 1,000 values is refused, as JSON and forms already were
- The README is short now; the details are in `docs/`

## [0.1.0] - 2026-12-25

The first public release.

### Added
- Control plane for Envoy: sites, pools, monitors, traffic rules, host rewriting, draft/publish/rollback
- Certificates by ACME DNS-01 and by import, with automatic renewal
- Administration API with first-run setup, roles, login throttling and an audit log
- Launcher with signed in-app updates, trial period and automatic rollback
- All-in-one container image
- User management with four roles, temporary passwords and `f12 reset-password` for emergencies
- Export and import of an installation as one encrypted file, also as a copy for testing
- One-time codes for sign-in from any authenticator app, with recovery codes for a lost phone
- Several hosts: one holds the settings, others carry traffic. They join with a one-time code, identify themselves
  with certificates from F12's own authority, and only get the sites and keys of their group
- Hosts page, `f12 node` commands, and images and compose files for separate control and proxy containers
- Attack filter for each site with Coraza and the OWASP Core Rule Set 4.25.3: learning or blocking, filter profiles,
  a page with everything it found on all hosts, and narrow exceptions for false alarms
- New rules for the attack filter without an update of F12: signed, tried for seven days beside the ones in use, and with
  a way back
- Request limits per visitor, for a whole site and for single paths; the site list shows what goes over them
- Sign-in for visitors with OpenID Connect, such as Radish, Keycloak or Entra ID: only chosen groups reach a site, the app
  learns who it is, and single paths can stay open
- Blocking of addresses with a bad reputation with CrowdSec: watching or blocking, on every host, with exceptions for
  networks and sites. Sites stay open if CrowdSec is away
- PostgreSQL as the database, with a second control host that takes over when the active one fails
- New settings go to one host of each group first, and only reach the others if it does well
- Helm chart for Kubernetes, and a Keepalived template for two machines that share one address
- A health check for load balancers on port 8183, which fails before a host stops
- Proxmox: a script that creates an LXC container with F12 in it, without Docker, from a signed package
- `f12 migrate db` moves an installation from SQLite to PostgreSQL in one step, with a rehearsal that changes nothing
- Web interface with a Quick and an Enterprise view, first-run steps and live traffic paths
- A page for each site shows its requests, errors, response time and attacks, with charts of the last minutes
- The page of a site shows how much of its traffic each host carries
- The Hosts page shows how good the connection of each host is, and the event log says when hosts join or are removed
- Visitors that F12 keeps out see a page with a support ID and the time. **Attacks** and the search find the request by this ID
- Hosts that only carry traffic keep an encrypted copy of their last settings, so they can restart while the control host is away
- Two LXC containers can share one address with Keepalived (`f12-lxc.sh --shared`, or `share` later). If one fails, the other has it
  within a few seconds
- **Standby** on the Hosts page takes a host out of service without stopping it, for example before an update. The page also shows
  which host has the shared address
- Sign-in for administrators with OpenID Connect, with a role for each group
- Scripts in Lua that change requests and answers, with templates and a trial on an example
- Certificate requests (CSR) for your own authority, a choice of keys, and several DNS providers at once
- A learning report that groups what the attack filter found, to make exceptions before it starts blocking
- A dashboard with the health of F12, and an event log that keeps when each problem began and ended
- A search for sites, servers and pages, with Ctrl or Cmd and K
- Requests that try to get past a rule with an encoded slash, such as `/open/..%2fadmin`, are refused on every site
- Request headers with an underscore in their name are dropped, as nginx does. Many apps cannot tell `X_Name` from
  `X-Name`, so a visitor could use them to send headers that F12 removes
- The licences of all software in F12, in `THIRD_PARTY_NOTICES.txt`, the images and the packages
