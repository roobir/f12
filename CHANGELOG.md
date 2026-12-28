# Changelog

All notable changes to F12. The format follows [Keep a Changelog](https://keepachangelog.com) and
the versions follow [SemVer](https://semver.org).

## [Unreleased]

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

**A security update of the attack filter. Install it soon.** Coraza 3.9.0 closes 117 vulnerabilities, five of them high. Many let a request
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
