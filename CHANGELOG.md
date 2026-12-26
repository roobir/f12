# Changelog

All notable changes to F12. The format follows [Keep a Changelog](https://keepachangelog.com) and
the versions follow [SemVer](https://semver.org).

## [Unreleased]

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
