# F12 Phase 0: architecture and design

Status: **revision 3, accepted on 2026-12-23**, including the seven decisions in §14.
Revision 2 adds the SemVer contract (§6), the bootstrap launcher and in-app updates (§7), the signature pipeline (§8) and the
design system (§11). Revision 3 adds the three deployment flavors, node enrollment, rulepack sync and migration (§9).
Edge cases are in §13 and the decisions in §14.

Upstream facts were checked on 2026-12-23 against Envoy v1.40.2, Coraza v3.9.0, CRS v4.32.0 / v4.25.3 LTS,
Built On Envoy (BOE) `main`, lego v5.10.3 and Go 1.27.5.

**Tested, not assumed.** Prototype code ran against a real Envoy 1.40.2 on macOS arm64. The test suites have since repeated it on Linux arm64 and amd64 (amd64 under Rosetta, December 2026).

| Question | Result |
|---|---|
| Does stock Envoy load Coraza with CRS from disk? | Yes. XSS, SQL injection and path traversal blocked; p50 0.39 ms, p99 0.92 ms per request |
| Memory of the whole Envoy process with WAF | About 100 MB with 1 policy, 165 MB with 20 separate policies |
| Do path- and parameter-scoped exclusions stay scoped? | Yes, with the `:path` detail in §5 |
| Does traffic survive a control-plane restart? | Yes. 3 s without a control plane: 197,637 requests, 0 failed |
| Do configuration changes drop requests? | No. 10 commits under load: 9,993 requests, 0 failed |
| Does a configuration Envoy rejects do harm? | No. The previous one keeps serving and the snapshot is not saved |

## 1. Accepted changes to the brief

These parts of the brief do not work as written in current Envoy/Coraza.

| # | Brief | What upstream does | Design |
|---|---|---|---|
| 1 | Path-scoped exclusions via `SecRuleUpdateTargetById` | That directive is load-time and applies to the whole WAF instance; it cannot see a path | Path/parameter scope uses a runtime rule: match path, then `ctl:ruleRemoveTargetById=<id>;ARGS:<name>`, loaded before CRS. `SecRuleUpdateTargetById` is used only for whole-virtual-server scope |
| 2 | Regex rewrite of `Host` | Envoy has literal, header, path-regex and format-string host rewrites, but no regex over the incoming Host | Literal rewrites stay native; wildcard/regex goes through the F12 rewrite filter (§5) |
| 3 | Regex match on health-check body | Envoy's HTTP monitor matches substrings only | Phase 1: status + substring. Regex later, as a health checker in our module |
| 4 | Forced Offline drops immediately | Envoy only force-closes connections made by `tcp_proxy` | L4: immediate drop. HTTP: no new requests at all, even sticky ones; requests in flight finish. BIG-IP also lets active connections finish |
| 5 | Priority group "fewer than N members" | Envoy uses a health percentage and spills traffic gradually | Set `overprovisioning_factor = 100 × members / N`: primary keeps 100% while N or more are healthy, then shares with standby |
| 6 | Valkey for shared OIDC sessions | Envoy's `oauth2` filter keeps its state in cookies | Nodes share only the HMAC secret over SDS. Valkey is needed for global rate limits only |
| 7 | xDS socket in `/tmp` | `/tmp` is world-writable | `/run/f12/xds.sock`, mode 0600, on tmpfs |
| 8 | Zero env vars + web setup wizard | Whoever reaches the port first becomes admin | Still zero env vars, but the wizard asks for a one-time token printed in the container log |

Additions the brief does not mention, all needed:

- **`Origin`/`Referer` request rewrite.** After a Host rewrite, a backend that compares `Origin` with `Host`
  (CSRF checks, WebSocket handshakes) rejects the request. This is a toggle in the rewrite profile, on by default.
- **Host/SNI guard.** With wildcard certificates browsers reuse one HTTP/2 connection for several hostnames, which could
  carry a request around a client-mTLS virtual server. Each filter chain gets its own route table and answers 421 for others.
- **Trusted-proxy handling for Cloudflare Tunnel.** Otherwise every visitor has the tunnel's address, and one CrowdSec
  ban blocks everyone.

## 2. Components

```mermaid
flowchart LR
  subgraph C["f12-aio container"]
    L["f12-launcher (PID 1, from the image)"]
    L -->|"starts the newest good version"| F["f12 control plane + GUI"]
    L -->|supervises| E["Envoy + libf12waf.so (from the image)"]
    F -->|"ADS over /run/f12/xds.sock"| E
    E -->|"audit log, stats"| F
    F -->|"status, update request"| L
  end
  F --> D[("/data")]
  L --> D
  Client --> E --> Backends
```

- **The launcher runs `f12` and Envoy side by side.** Envoy is not a child of `f12`, so replacing `f12` never touches traffic (tested above).
- The launcher is small on purpose: no network access, no database, no GUI. It verifies, starts, watches, reverts and reaps processes.
- `f12` subcommands: `serve`, `agent`, `migrate`, `bundle`, `node`, `backup` (§9).
- **Split flavors:** `f12-control-plane` runs launcher + `f12`. `f12-data-plane` runs launcher + Envoy + `f12 agent`. The agent relays xDS over mTLS, installs rulepacks and ships events.
- **Envoy always talks to a local socket**, served by `f12` in AIO and by the agent elsewhere. Envoy's own bootstrap is therefore the same in every flavor.

## 3. Repository layout

```text
cmd/f12/  cmd/f12-launcher/  cmd/f12-release/     server; PID 1; build, sign and verify releases
internal/
  model/  store/  secrets/      objects and validation; database and migrations; encryption
  compile/  xds/  rollout/      snapshot -> Envoy resources; ADS server; commit, canary, rollback
  waf/  signatures/             policies, exclusions, events; rulepack pipeline
  release/  launcher/           manifests, SemVer, signatures; process supervision and rollback
  acme/  auth/  api/  resolver/ certificates; sign-in and roles; REST + SSE; member DNS
plugins/coraza/  plugins/rewrite/
web/                            React + TypeScript + Vite + Tailwind + shadcn/ui
deploy/docker/                  one Dockerfile, all targets
deploy/aio/  deploy/stack/      flavor 1; flavor 2
deploy/enterprise/  deploy/helm/  flavor 3
test/e2e/  test/upgrade/        real Envoy; every supported version-to-version path
docs/  docs/adr/                guides; one record per architecture decision
.github/                        issue forms, PR template, CODEOWNERS, workflows
README  CHANGELOG  CONTRIBUTING  SECURITY  LICENSE  .repo-standards.json
```

- One `go.mod`, so the in-process validator and `libf12waf.so` are always built from the same Coraza version.
- **Git flow:** changes reach `main` by pull request; `vX.Y.Z` tags are made on `main` only. The changelog follows Keep a Changelog.
- **Language:** Go, because Coraza and the Envoy control-plane library exist only there. There is no importer for other proxies.
- **Merge gate:** unit, e2e and upgrade tests; `govulncheck`, gosec, Semgrep; Trivy for dependencies, images and configuration; gitleaks over the full history; `npm audit`; licence check. HIGH or CRITICAL findings block, and an exception needs a written reason and an expiry date.
- **Every release** has update manifests and packages signed with Ed25519. Planned: an SBOM, build provenance, and images signed with Cosign.

## 4. Data model

Configuration objects are stored as validated JSON documents, one row per object (`kind`, `id`, `name`, `version`, `body`),
because they are always loaded, compared and frozen as a whole. This also means most MINOR releases need no table change.
Operational data has its own tables. The names below are object kinds or tables; `version` is the optimistic lock.

| Area | Tables (key columns) |
|---|---|
| LTM | `virtual_servers` (name, kind http/tcp/tls_passthrough, bind, port, hostnames[], tls_profile, default_pool, waf_policy, rewrite_profile, enabled) · `tls_profiles` · `pools` (algorithm, upstream_tls, sni_mode, min_active_members, breakers, outlier) · `pool_members` (address, port, weight, priority_group, state enabled/drain/offline) · `monitors` + `pool_monitors` · `persistence_profiles` |
| Policy | `traffic_policies` → `policy_rules` (order, match JSON, actions JSON) · `rewrite_profiles` (mode literal/regex, host map, xf_headers, rewrite_origin, rewrite_location, rewrite_cookies) · `trusted_proxies` · `error_pages` |
| WAF | `waf_policies` (mode, paranoia, thresholds, inspection, body_limit, over_limit_action, rulepack, custom_rules) · `waf_exclusions` (virtual_server, path_match, rule_id, target, source_event, created_by, expires_at) · `rulepacks` (version, sha256, state downloaded/staged/active/retained, staged_until, dry_run_report) |
| Certificates | `acme_accounts` · `dns_providers` (type, secret_id, resolvers) · `certificates` (sans[], source acme/import, not_after, secret_id, last_error) |
| Identity | `users` (argon2id, totp_secret_id, role) · `sessions` · `identity_providers` · `access_policies` (idp, allowed groups/claims, header map) |
| Rate/IP | `rate_limits` · `crowdsec_profiles` (action, fail_mode, lapi, secret_id) |
| Updates | `schema_info` (version, min_reader) · `update_events` (component, from, to, result, reason, acknowledged_by) |
| Operations | `snapshots` (seq, sha256, canonical JSON, author, comment, parent) · `rollouts` (snapshot, stage, node results) · `nodes` (zone, cert_fingerprint, versions, last_seen, acked_snapshot) · `audit_log` (append-only) · `security_events` · `settings` |
| Secrets | `secrets` (kind, version, wrapped_data_key, nonce, ciphertext) |

- GUI edits change a **draft**. Commit freezes it into a snapshot. Quick Mode commits on save; Enterprise Mode shows a diff first.
- Snapshots hold secret *references*, never values. Rolling back configuration does not bring back an expired certificate.
- `security_events` is capped by age and row count and lives in a **separate SQLite file**, so an attack cannot fill or lock the config database.
- Each secret has its own data key, wrapped by the master key. `/data/secrets.key` sits beside the database it protects, so a
  stolen `/data` backup reveals everything. The wizard says so and offers `F12_ENCRYPTION_KEY_FILE`.

## 5. xDS translation pipeline

1. **Load** the draft in one read transaction.
2. **Validate the model**: references, hostname overlaps, port conflicts, certificate coverage. `*.example.com` does not cover `a.b.example.com`.
3. **Validate the WAF**: build each distinct policy with in-process Coraza, using the real rule files.
4. **Compile** to typed protos and run their generated validation. Output is deterministic, so equal input gives an equal hash.
5. **Preflight**: AIO runs `envoy --mode validate` on the rendered config; with several hosts in a group, one gets the settings first (`internal/hosts/trial.go`). As built, it is compared with its neighbours for `tryForSecs`; nothing is stored until all hosts have confirmed, so a new control host returns everyone to the last stored version.
6. **Commit** the snapshot, then publish per node over ADS (clusters and endpoints before listeners and routes).
7. **Confirm**: every node must ACK. A NACK stops the rollout, keeps the last good config and shows Envoy's message in the GUI.

| F12 object | Envoy resource |
|---|---|
| Port + TLS profile | LDS listener; one filter chain per TLS profile, matched on SNI |
| HTTP virtual server | RDS virtual host, with WAF/OIDC/limits as per-route config. Adding a site causes **no listener change and no drain** |
| TLS passthrough / TCP | LDS filter chain with `tcp_proxy`; can share port 443 with HTTP sites through SNI |
| Pool | CDS cluster, type EDS |
| Members | EDS. F12 resolves DNS names itself and keeps the last good answer, which fixes the current 502s after a container is recreated |
| Drain / Forced Offline | EDS `DRAINING` with `override_host_status` admitting sticky clients / EDS `UNHEALTHY`, which excludes them |
| Cookie persistence | `stateful_session` cookie filter |
| Certificates, tokens | SDS; rotation drops no connections |

**HTTP filter order** (requests run downwards, responses upwards):

```text
early header mutation   strip client-sent X-Auth-Request-*, X-F12-* and untrusted X-Forwarded-*
ip_tagging, rbac        CrowdSec: Envoy keeps the list itself and reloads it from a file
local_ratelimit         cheap rejections first
coraza (enforcing)      F12 WAF module
coraza (shadow)         only while a rulepack is staged; detection only
oauth2, jwt_authn, rbac OIDC login, claims, groups
ratelimit               global; can key on identity
stateful_session        persistence
lua: f12 rewrite        last before the router, first on responses
router                  upstream TLS; auto_sni + auto_san_validation
```

**Host rewrite, step by step** for `app.example.com` → `app.cloud.example.com`:

1. Routing, WAF and OIDC all see the **original** host.
2. Before any filter, `X-Forwarded-Host` is overwritten with the real client host, so it cannot be spoofed. The rewrite filter later sets `:authority`, then `Origin`/`Referer` if enabled.
3. The router sets upstream SNI after host rewriting (confirmed in `router.cc`), so SNI and certificate checks follow the new host.
4. On the response, `Location` and `Content-Location` are mapped back only when their host matches the rewrite map. Other redirects are untouched.
5. Each `Set-Cookie` is handled separately, never comma-joined. Its `Domain=` is mapped back; host-only and `__Host-` cookies are left alone.

Not covered: absolute URLs inside HTML/JSON bodies, CSP headers and OIDC `redirect_uri` values. Apps that build links from
`Host` should read `X-Forwarded-Host` or keep their original host.

**WAF wiring**

- `libf12waf.so` is a thin build of BOE's Apache-2.0 `coraza-waf` package, not a fork. Only **one Go module** can safely live in an Envoy process, so future Go filters join this file.
- Load it from local disk only. A *remote* module that fails to download makes Envoy skip the filter, i.e. **fail open**.
- Rules are read from `/data/signatures/crs/<semver>/` (§8). Directories are never edited in place; an update is a new path and therefore a new snapshot.
- The launcher must start Envoy with `GODEBUG=cgocheck=0`. Without it the Go module crashes Envoy on the first request.
- A query-parameter exclusion must also exclude the target `REQUEST_HEADERS::path` for the same rules and path. The module passes Envoy's `:path` as a header, so the same text otherwise still matches there. One-click exclusions add both.
- Identical policies share one compiled WAF; each virtual server with its own exclusions adds another, at about 3-4 MB each (measured).
- Uploads: inspect the first N bytes, then stream the rest (default), or reject with 413. The uninspected tail is a real gap and is labelled so in the GUI.
- WebSocket traffic is inspected at the handshake only, not per frame.
- Events: the module redacts each event and sends it over a UNIX socket to the F12 process beside it, so matched text never touches the disk unredacted. The module's option to log through Envoy is unsuitable because it reduces large records to rule IDs.

## 6. SemVer contract

One product version covers the `f12` binary, the images and the release manifest. The database schema has its own integer.

| | PATCH `1.0.x` | MINOR `1.x.0` | MAJOR `x.0.0` |
|---|---|---|---|
| Contents | Bug, security and GUI fixes | Compatible features | Breaking schema, Envoy line change, `.so` ABI change, base OS/runtime |
| Database | No change | Additive only | Any |
| In-app update | Yes, one click or scheduled | Yes, one click | **Refused; pull the new image** |
| Backup of `/data` | No | Database only | Full, automatic, before migrating |

**Rules that make this true**

1. **"Envoy major" means the Envoy release line.** Envoy has been 1.x for years, so taken literally the rule would never fire. A new line (1.40 to 1.41) is MAJOR only if generated configuration or the module ABI changes incompatibly; otherwise it ships in a MINOR *image*. Envoy patch fixes ship in a PATCH image.
2. **MINOR migrations must be readable by the previous MINOR.** Crash rollback starts the old binary on the new schema. So: only new tables or nullable columns, no renames, no new meaning for old values, and old code ignores fields it does not know. Removal happens in the next MAJOR.
3. **The schema records who may read it.** `schema_info.min_reader` is the oldest version allowed to open the database. Older binaries refuse to start and name the backup to restore.
4. **CI enforces it.** A PATCH with a migration fails the build. For each MINOR, CI upgrades a filled database, starts the *previous* release on it and runs the test suite.
5. **Before 1.0**, SemVer allows any change in `0.x.0`. During 0.x the updater therefore treats MINOR as MAJOR: only `0.y.z` patches install in-app.
6. Pre-releases (`1.3.0-rc.1`) sort before their release and appear only on the opt-in preview channel. Build metadata is ignored. Development builds are `0.0.0-dev` and never self-update.

**MAJOR upgrade:** the new image starts, the launcher sees an older schema, checks free space, writes `/data/backups/pre-2.0.0-<time>/`, verifies it, then migrates. If the backup fails, nothing is migrated. SQLite is copied with `VACUUM INTO`, because copying a live WAL database can corrupt it. For PostgreSQL, F12 requires confirmation of a DBA backup instead.

## 7. Launcher and in-app updates

### `/data` layout

```text
/data/
  f12.db  events.db               configuration; security events (separate, size-capped)
  secrets.key                     0600; or an external F12_ENCRYPTION_KEY_FILE
  bin/
    f12-1.4.2  f12-1.4.3          overlay binaries, 0500
    f12-1.4.3.manifest.json(.sig) kept for verification at every start
    current -> f12-1.4.3          atomic symlink
    state.json                    trial, known-good and quarantined versions
  signatures/crs/4.25.3/rules/    rule packs in use; copies, as the database holds the packs and their state
  backups/                        excluded from backups themselves
```

### Images

| Target | Base | Contents |
|---|---|---|
| `web`, `build`, `waf-module` | Node 24 / Go 1.27 | GUI bundle; static `f12` and `f12-launcher`; `.so` with cgo, per architecture |
| `control-plane` | distroless static | launcher, baseline `f12` |
| `data-plane` | `envoyproxy/envoy:distroless` by digest | launcher, `f12` agent, Envoy, `.so` |
| `aio` | same as `data-plane` | adds the baseline rulepack, so first boot works offline |

All images are non-root, with a read-only root and no capabilities. Launcher, Envoy, `.so` and the trusted public keys come only from the image; nothing in `/data` can replace them.

**Home `compose.yml`:**

```yaml
services:
  f12:
    image: ghcr.io/roobir/f12-aio:1
    restart: unless-stopped
    read_only: true
    cap_drop: [ALL]
    tmpfs: [/run/f12]
    ports: ["80:8080", "443:8443/tcp", "443:8443/udp", "8181:8181"]
    volumes: [f12-data:/data]
volumes:
  f12-data:
```

This is `deploy/aio/compose.yaml`. The other flavors are in §9.

### Every boot

1. Read the baked version **B** and the overlay version **O** from `current`. A missing, foreign or path-escaping link counts as no overlay.
2. Drop O if it is quarantined, has another MAJOR than B, or fails signature or checksum.
3. Start the **newer** of B and O; on a tie, use B. An old volume can never shadow a newer image.
4. Delete older overlays only **after** the chosen version is ready. If a new image turns out to be broken, the last good overlay still exists.

The verified file is opened once, copied to a sealed in-memory file and executed from there, so it cannot be swapped between check and start.

### Installing an update

```mermaid
sequenceDiagram
  participant G as GUI
  participant F as f12 1.4.2
  participant L as Launcher
  participant N as f12 1.4.3
  G->>F: Install 1.4.3
  F->>F: Check signature, SHA-256, MAJOR, engine, disk space
  F->>F: Write bin/f12-1.4.3, back up database if MINOR
  F->>L: Activate 1.4.3
  L->>L: Verify again, mark as trial, flip current
  L->>F: SIGTERM, finish open API calls
  L->>N: Start (Envoy keeps serving)
  alt Ready within 15 s
    N->>L: Ready
    L->>L: Mark known good
  else Crash or timeout
    L->>L: Quarantine 1.4.3, flip current back
    L->>F: Start 1.4.2
    F->>G: Alert: 1.4.3 was reverted, with the reason
  end
```

- **Ready** means: database open, API answering, last snapshot loaded, xDS listening. It must *not* depend on DNS, ACME, CrowdSec, an identity provider or the internet, or an outage elsewhere would revert a good release.
- **Migrations** report progress, and the 15 seconds start when they finish. A migration has its own limit of 10 minutes.
- **Probation** lasts 10 minutes after readiness. Three crashes in that time also revert. The counter is on disk, so a container restart does not reset it.
- **Quarantined versions** are not offered or installed automatically again. An admin can retry one explicitly.
- **SIGTERM to the container** stops `f12` first, then drains Envoy (GOAWAY, wait, stop).

### What the updater refuses

| Check | Reason |
|---|---|
| Signature by a key in the image; then SHA-256, size, OS and architecture | The key verifies; the download server is not trusted |
| Same MAJOR as the image (and same MINOR during 0.x) | Shows "Version 2.0.0 needs the new container image" with the exact steps |
| Not older than the running version; manifest not expired | Stops an attacker from replaying an old, vulnerable release |
| `engine` in the manifest equals the image's engine | The binary must be built with the same Coraza as the pinned `.so`; otherwise validation and enforcement differ |
| `/data` allows execution | Tested directly, not guessed from a read-only root |

`F12_DISABLE_SELF_UPDATE=true` removes the install buttons and ignores overlays; version notices and signature updates keep working.
It is the default in the Helm chart and in `deploy/enterprise/`. Data planes never update themselves; they follow their image. Updates can also be uploaded as a file or fetched from an internal mirror.

### What still needs a new image

Envoy, `libf12waf.so`, the launcher and the base system. **The GUI therefore shows two versions, `App 1.4.3` and `Engine 1.4.0 (Envoy 1.40.2, Coraza 3.8.1)`**, and raises a security alert when a newer engine fixes a vulnerability. Replacing the image briefly interrupts a single container. For uninterrupted engine upgrades, run two data-plane nodes and replace one at a time.

## 8. Signature and rulepack pipeline

Signature updates are independent of application updates and work in every mode, including with self-update disabled.

A pack is one file, `f12-rules-<semver>.tar.gz`, with the rules, a `manifest.json` and its Ed25519 signature. The manifest holds the SemVer, SHA-256 per file, changelog, minimum F12 version, an urgent mark and an expiry date. F12 works out itself which rule IDs are new or gone. A minimum Coraza version is not needed: the dry run uses the Coraza that Envoy uses.

| Step | What happens | Blocks activation |
|---|---|---|
| 1. Fetch | Leader downloads from the feed, or an admin uploads a file | - |
| 2. Verify | Signature, checksums, versions; safe unpacking with size limits and no links | Always |
| 3. Dry run | Compile the pack with **every** active policy, custom rule and exclusion | Any compile error |
| 4. Rule check | Compare every rule ID that policies and exclusions use with the new pack | Until acknowledged |
| 5. Stage | Old pack enforces; new pack runs in detection only, for 7 days | - |
| 6. Review | Show what the new pack *would* have blocked, by site and rule | - |
| 7. Enforce | Automatically when the window ends, or early by an admin | If a node lacks the pack |

- **Step 4 is needed because Coraza stays silent.** In a test, `SecRuleUpdateTargetById` failed on a missing rule, but `SecRuleRemoveById` and `ctl:ruleRemoveTargetById` were accepted without a word. Between CRS 4.25.3 and 4.32.0, 10 rule IDs disappeared and 16 are new.
- **How staging works.** CRS adds up scores over many rules, so one rule cannot simply be set to "detect". The old pack keeps blocking exactly as before while a second WAF filter evaluates the new pack without blocking. Changed rules are staged as well as new ones. While staged, WAF CPU and memory roughly double.
- **Emergency fix.** Staging also delays protection. A manifest can mark a rule as urgent; the GUI then offers **Enforce now** for the whole pack. It never skips steps 2-4.
- **Rollback.** Active, staged and the previous 3 versions stay on disk. A rollback re-runs steps 3-4, because policies may have changed since.
- **Configuration snapshots do not pin a pack.** Restoring an old snapshot keeps the current pack, so a rollback never quietly brings back old signatures.
- **Several nodes.** The leader stores the verified pack in the database and the nodes fetch it from there (§9). Each node switches atomically; for a moment nodes may differ, so this is not one cluster-wide instant.
- **Who signs.** CRS signs its releases with GPG but publishes no manifest like this one. An F12 release job verifies the upstream GPG signature, runs the regression tests, builds the manifest and signs it. That job must run whenever CRS ships a fix.

## 9. Deployment flavors and portability

All flavors use the same code, the same release and the same configuration model. Only the wiring differs.

| | 1. Home (`aio/`) | 2. Stack (`stack/`) | 3. Enterprise (`enterprise/`, `helm/`) |
|---|---|---|---|
| Containers | `f12-aio` | control plane + data plane on one host | Control planes and data planes on many hosts |
| `F12_MODE` | `aio` | `control-plane`, `data-plane` | `control-plane`, `data-plane` |
| Database | SQLite | SQLite; PostgreSQL by profile | External HA PostgreSQL, leader election |
| xDS | Local socket | mTLS on the Compose network | mTLS between hosts |
| Enrollment | Not needed | Automatic | Token per node |
| Binary self-update | On | On for the control plane | Off |

```text
deploy/
  docker/Dockerfile                 targets: control-plane, data-plane, aio
  aio/compose.yaml
  stack/compose.yaml  .env.example  profiles: postgres, crowdsec, ratelimit, metrics
  enterprise/
    compose.control-plane.yaml      expects an external PostgreSQL
    compose.data-plane.yaml         one per edge host; no database, no master key
    compose.valkey.yaml  compose.crowdsec.yaml
    keepalived/                     VRRP template; the check asks port 8183
  helm/f12/                         control hosts, proxies; the active host keeps its own EndpointSlice
```

### PKI from the first boot

- The first boot of **any** flavor creates an internal root CA and stores it in the database, encrypted. AIO has it too, although it does not use it yet.
- The root signs one server certificate per control plane and one client certificate per node. Node certificates last 30 days and renew after 10.
- The control plane checks on **every** connection that the node is still enrolled, so `f12 node revoke` works at once, without waiting for expiry.
- A node's identity comes from its certificate, never from the ID Envoy sends. It receives only the sites, certificates and secrets of its **node group**, so a compromised DMZ node does not reveal internal ones.
- The root can be replaced: old and new are trusted together until all nodes have renewed.

### Enrolling a node

```mermaid
sequenceDiagram
  participant A as Admin
  participant C as Control plane
  participant N as Agent (data plane)
  participant E as Envoy
  A->>C: f12 node token create -name edge -address HOST -group dmz
  C-->>A: Token: address, CA fingerprint, one-time secret
  A->>N: Token as a secret file
  N->>C: TLS 1.3, check the CA against the fingerprint
  N->>N: Create a private key, which never leaves the node
  N->>C: Secret + certificate request
  C->>C: Check secret, expiry and first use, write audit entry
  C-->>N: Node certificate for group dmz
  N->>C: Reconnect with mTLS, open the xDS stream
  C-->>N: Snapshot that names CRS 4.25.3, with its SHA-256
  N->>C: Download the rulepack over the same mTLS identity
  N->>N: Check SHA-256 and signature, write locally
  N->>E: Only now pass the snapshot on
  E-->>N: ACK
  N-->>C: ACK
```

- Only a hash of the token is stored. It works once, and by default for 15 minutes.
- **The agent is the xDS relay, which is what makes "rulepack before ACK" enforceable.** If the pack cannot be fetched or verified, the agent rejects the snapshot with the reason and Envoy keeps its current configuration. Envoy talking to the control plane directly could not wait for a file.
- **Flavor 2 needs no manual step.** The control plane writes a rotating join token to a small volume that only the data plane mounts.
- **The edge keeps a copy.** A node keeps its identity, rulepacks and an encrypted copy of its last good configuration on a small volume, so it can restart while the control plane is away. The copy contains private TLS keys. Its key comes from outside the machine if `F12_ENCRYPTION_KEY_FILE` says so; otherwise it is on the same volume and only protects a copy of the one file. `F12_KEEP_SETTINGS=false` keeps everything in memory, and a node that restarts then serves nothing until the control plane returns.

**As built (December 2026).** Four details differ from the text above:

- The agent fetches a whole snapshot over HTTP/2 with mTLS and serves it to Envoy from its own xDS server, instead of
  passing on an xDS stream. It has to hold the complete snapshot anyway, to check rulepacks first and to bring back a
  crashed Envoy while the control plane is away.
- Each node resolves the names of pool members itself. A Docker name on an edge host means nothing to the control plane.
- An `aio` container accepts other nodes too. Traffic there does not depend on them.
- A node that refused the previous version already does not block the next one; its problem is its own.

**Bundles as built.** They hold the draft, and not the active configuration as well. Certificates and a DNS account that
already exist on the target always stay, as they have no draft to review. `--lab` leaves the DNS account out and turns
certificates into imported ones, which pauses ACME without another switch. The command line opens the database itself,
as `f12 node` does. `--with-users` is not built.

Not built yet: replacing the root CA, and the encrypted local copy of the last configuration.

### Command line

| Command | Purpose |
|---|---|
| `f12 migrate db` | Move from SQLite in `/data` to the PostgreSQL database in `F12_DATABASE_URL`. `-check` does it all and undoes it |
| `f12 bundle export --out f12.bundle` | Encrypted archive of the logical state |
| `f12 bundle inspect` / `f12 bundle import` | Show the contents / load as a draft. `--merge` or `--replace`, `--lab` |
| `f12 node token create` / `list` / `revoke` | Enroll, list and remove nodes |

- **Secrets are never arguments**, where other users and shell history could see them. The database password comes from `F12_DATABASE_PASSWORD_FILE`, the passphrase from a prompt or `--passphrase-file`. A URL that contains a password is refused.
- **`f12` on the path is the launcher**, which starts the *active* version. Otherwise `docker exec` would run the older binary from the image against a newer database.
- Commands on a running system go through its local admin socket. Only `migrate db` opens the database itself, and it needs F12 stopped.

### Moving between flavors

| Path | How | What does not carry over |
|---|---|---|
| 1 -> 2 | Stop AIO, start the stack on the same `/data` | Nothing |
| 2 -> 1 | The same, in reverse, if still on SQLite | Remote nodes |
| SQLite -> PostgreSQL | `f12 migrate db`, then point F12 at PostgreSQL | Sessions; security events unless `-events` |
| Any -> any | `f12 bundle export` and `import` | See below |

**1 -> 2.** Both images use the same user ID and `/data` layout. A lock on `/data` stops AIO and the stack from running on it together. Ports 80 and 443 move from one container to the other, so expect a short interruption.

**`migrate db`** follows a fixed order: lock the source; check that both schemas match and the target is empty; check the key; copy everything in one PostgreSQL transaction; compare row counts and decrypt every secret from the target; commit. Any failure leaves PostgreSQL empty. SQLite is not changed, but gets a note beside it (`moved-to-postgresql.json`) so that nobody starts it again by accident and creates a second, diverging installation. As built, it compares every row and not only their number, and takes the lease of the target, so no control host can start there meanwhile. The empty tables for the lease stay after a failure.

**Bundle.** One archive in the standard `age` format, encrypted with a key derived from the passphrase.

| Included | Not included |
|---|---|
| Sites, pools, monitors, rewrite and TLS profiles | Internal root CA and node certificates: nodes enroll again |
| WAF policies, custom rules, exclusions | Sessions, security events, audit log |
| ACME accounts, DNS credentials, TLS certificates and keys | Snapshot history; only draft and active are exported |
| OIDC providers with their client secrets | Admin accounts, unless `--with-users` |
| CRS manifests; the packs too with `--with-rulepacks`, for closed networks | Binaries |

- Import always creates a **draft** and shows a diff. Nothing goes live until someone publishes it.
- Anything the target cannot do is listed before import, for example a cluster-wide rate limit on AIO. It is never dropped silently.
- A bundle from a newer F12 with unknown fields is refused; bundles from older versions are upgraded.
- **`--lab` is for the 3 -> 1 case.** A lab copy of production would otherwise renew the same certificates and send traffic to production servers. This option pauses ACME and notifications, and disables all pool members until each is re-enabled or remapped.
- Export needs an admin to sign in again and is audited. It is the one place where secrets leave F12, and only in encrypted form.

### The four guardrails

| Guardrail | Built in as |
|---|---|
| 1. No shared disk | Packs are stored in the database; mTLS download; the agent holds the snapshot until the pack is verified |
| 2. PKI from day one | Root CA created in every flavor, stored encrypted |
| 3. Key continuity | `F12_ENCRYPTION_KEY_FILE` (preferred) or `F12_ENCRYPTION_KEY`; setting both is an error. The database holds an encrypted check value: a wrong key stops startup and `migrate db` before anything is written. Bundles use the passphrase instead |
| 4. Compose hygiene | No `container_name` on scalable services, `service_healthy`, `_FILE` for every credential; CI checks these files |

An `aio` install that starts with a generated `/data/secrets.key` can later adopt an external key: `f12` re-encrypts the per-secret keys, not the data. If both exist and differ, startup stops and names both sources.

**Compose behaviour tested on Docker 29.10.2 / Compose 5.8.1:**

| Pattern | Result | Consequence |
|---|---|---|
| `depends_on` a service in an inactive profile | Fails: "depends on undefined service" | Use `required: false` with `service_healthy`; tested, works |
| Two data planes with fixed host ports | Second fails: "port is already allocated" | Removing `container_name` is not enough. One data plane per host; scale by adding hosts |
| Secret file with mode 0600, non-root container | "Permission denied" | The file must be readable by F12's user ID. Startup names the file and the fix |

## 10. First run and certificates

**Wizard:** setup token from the container log, admin account and optional TOTP, Quick or Enterprise view, trusted proxies (Cloudflare Tunnel preset), optional Cloudflare token (tested on Let's Encrypt staging, then wildcards), WAF preset (default: learning, paranoia 1), update preferences, first site.

ACME checks use public resolvers by default, because AdGuard rewrites `*.example.com` locally and would break propagation checks. The `Exec` DNS provider stays off unless enabled by an environment variable, since it lets a GUI admin run commands.

## 11. Quiet design system

**Principle: as in a control room.** Surfaces are quiet, so whatever has a colour is seen from across the room, and each colour has one meaning.
Cyan or blue is traffic and the page you are on, and blue makes changes live. Green is healthy. Amber means "look at this before it breaks" and red
means "this is broken" where it fills a block, or "blocked" on a label. A site with blocked attacks still says that it is healthy.
Pages use the full width of the screen and arrange themselves by the room they have, not by the size of the window.

- **Themes.** Deep slate (the default, `dark` in the code), Black, Light, Dark green and Dark blue, in `web/src/themes.css`. Each browser remembers
  its own choice, so a wall screen can differ from a laptop, and the sign-in page uses it too. `public/theme.js` sets it before the first paint.
  A new theme is one block of tokens there and one line in `web/src/lib/theme.ts`.
- **Tokens.** Surfaces are `canvas`, `card`, `panel` (buttons, and rows under the pointer) and `input`. `border` separates, `control` is the edge
  of what can be operated. `text`, `muted` are ordinary; `accent` fills the main button, `traffic` (lines, bars and the open page) is cyan or blue, `live` is blue, `ok` is green, `pending` is amber and `stop` is red.
- **Filled blocks.** `alarm` and `caution` fill a banner, a tile or a row. They are the same in every theme and give all that is inside its colours.
- **Badge.** A shield with six sides; `web/src/components/logo.tsx`, and `web/src/assets/f12.svg` without details for the browser tab.
- **Contrast.** `themes.test.tsx` checks every pair in use in every theme: 4.5 for words, also on tinted labels, 3 for shapes and edges (WCAG 2.2 AA).
- **State is never colour alone.** Each state has its own shape and a word: filled circle (healthy), half circle (draining,
  waiting), square (switched off), triangle (failed), shield (blocked), ring (not known, or not in use).
- **Type.** The typeface of the system; JetBrains Mono, served by F12, for addresses, rules and code.
  Numbers are tabular. No font server is needed and the CSP stays strict.
- **The dashboard answers in this order:** a banner says how many things need somebody and which, in green, red or, without news, no
  colour; then figures, traffic and F12 itself; then all sites in one line that opens to a tile for each, the ones in trouble first;
  then attacks.
- **Gauges** show a marker on a scale whose normal range is filled, so that "is this normal?" needs no reading.
- **A sidebar** has the sections, with the pages of the current one below it. It is a menu on small screens.
- **Quick mode** is one list of sites with one form. **Enterprise mode** adds the F5-style objects. Same components, same URLs, so switching keeps your place.
- A bar appears whenever the draft differs from what is running, with **Review and publish**.
- Nothing moves by itself, except the picture of the traffic, which can be paused and rests for those who want less motion. Keyboard use and WCAG 2.2 AA are part of "done".
- **Lines** are smooth but never rise above or fall below their points (`web/src/lib/chart.ts`), so no peak is made up.
- **History.** Until 24 December 2026 the panels were square and black was the default. Before that this was "Obsidian & Neon": near-black with neon signals. [`design/preview.html`](design/preview.html) still shows its first version.

## 12. Roadmap and trade-offs

| Phase | Scope | Done when |
|---|---|---|
| **1** | Control plane, xDS, LTM, rewrite, Cloudflare wildcards, wizard, GUI in both modes; launcher, SemVer gate, signed in-app updates; **flavors 1 and 2 on SQLite, internal PKI, agent relay, enrollment, `bundle`** | All tests at the top repeat on Linux amd64 and arm64; launcher tests pass; 1 -> 2 -> 1 and a bundle round trip lose nothing |
| **2** | Coraza, WAF policies, signature pipeline, **rulepack sync to nodes**, events, one-click exclusions | CRS regression suite passes; an exclusion works on its path and parameter and nowhere else; a node with a corrupt pack rejects the snapshot and keeps serving |
| **3** | OIDC, CrowdSec, rate limits, **their profiles in `stack/`** | Spoofed `X-Auth-*` never reaches a backend; login works with Radish |
| **4** | PostgreSQL, leader lock, **`migrate db`, flavor 3, Helm**, canary rollout, Keepalived | Killing the leader mid-update causes no duplicate work; an interrupted `migrate db` leaves the target empty; a bad canary stops the rollout |

**Correction (December 2026).** This document said that the database layer was written for PostgreSQL from Phase 1 and
that CI tested both. That was not so: PostgreSQL arrived with Phase 4. The queries are the same for both; each has its own
schema, and a test compares them. CI runs every test that touches the database on both.

**Taking turns as built.** Instead of an advisory lock, the active control host holds a lease of 15 seconds in a table and
renews it every 3. It gives up after 10 seconds without success, before anyone else may take over. Each turn has a number,
and every change checks in its own transaction that the number is still the current one, so a host that was frozen or cut
off cannot write. A lease also works through PgBouncer in transaction mode. Waiting control hosts do not open their ports.
In-app updates are off with PostgreSQL. Not built: noticing that a failover to an asynchronous replica lost the last
version. F12 then publishes the one in the database.

**Launcher tests (Phase 1):** crash on start; hang; crash after 9 minutes; power loss during the flip; old volume with new image; new volume with old image; tampered binary; wrong key; expired manifest; downgrade; `v2` offered to `v1`; full disk; noexec `/data`; broken new image with a good overlay.

| Question | Default | Why |
|---|---|---|
| Coraza build | Pure Go | Fast enough in the test; simplest to patch |
| `Location`/`Set-Cookie` rewrite | One fixed Lua script; regexes run in Envoy's own engine | Header mutations cannot edit repeated cookies. No user-written Lua |
| HTTP/3 | On in AIO, off in HA | HA needs load balancing by QUIC connection ID first |
| WAF position | Before OIDC | Protects the login flow |
| CrowdSec outage | Fail open with an alert | Losing it should not take every site down. Known blocks stay until they end. The list is in Envoy instead of behind `ext_authz`, so no request waits for F12 and blocking survives its updates |
| Update checks / automatic patches | Checks on, automatic install off | An owner opts in to unattended change |

## 13. Edge cases to know about

1. **An in-app update can hide an unpatched Envoy.** App 1.4.3 on an image from 1.4.0 still runs the old Envoy. The two version numbers and the engine alert in §7 exist for this.
2. **Image scanners do not see overlay binaries.** Trivy on the image reports the baked version. An SBOM for each release is planned. F12 exposes the running versions at an authenticated endpoint for inventory tools.
3. **`/data` becomes executable code.** Whoever can write there can place a binary, but it will not start without a valid signature. The signing key therefore matters more than anything else in the project.
4. **Losing the signing key.** Images carry a current and a next public key, so a key can be rotated by update. If both are lost or stolen, only a new image helps.
5. **Hardened homes.** The sample compose file uses a read-only root *and* supports updates, because only `/data` needs to allow execution. Turning updates off for every read-only root would have disabled them in our own recommended setup.
6. **Downgrading the image** does nothing while a newer overlay of the same MAJOR exists: newest wins. A real downgrade needs the overlay removed (`f12-launcher reset`) and a schema that allows it.
7. **Restoring a backup** also restores the encryption key and old certificates. Backups are as sensitive as `/data` and are written with mode 0600.
8. **Mixed versions.** During a rolling upgrade two control-plane versions share one database. MINOR rule 2 in §6 makes that safe; only the leader migrates. Agents may be one MINOR behind, so upgrade control planes first.
9. **Clock errors.** A wrong clock can make a valid manifest look expired. The message names the clock as a possible cause. The same applies to node certificates.
10. **DMZ to internal.** Edge nodes open the connection to the control plane, so the firewall needs one port from the DMZ inwards. Put the control plane in a management zone. Because the agent is a relay, F12 can later add the reverse direction without touching Envoy.
11. **Load balancers in front of control planes** must pass TLS through. Terminating it would remove the node's identity.
12. **PgBouncer** in transaction mode would break an advisory lock, so F12 uses a lease instead (see §12). Not tested with PgBouncer yet.
13. **PostgreSQL failover** to an asynchronous replica can lose the last published snapshot. Planned: F12 detects the mismatch and asks which one to keep. As built, the one in the database wins.
14. **A lost bundle passphrase cannot be recovered**, and a lost encryption key makes the database's secrets unreadable. The wizard tells the owner to store the key elsewhere.

## 14. Decisions (2026-12-23)

1. **Envoy runs beside `f12`, not under it.** Only stopping the container stops Envoy; an `f12` update never does.
2. **Staging keeps the whole old pack enforcing** while the new pack only detects. CRS adds up scores across rules, so rules cannot be staged one by one.
3. **In-app updates during 0.x are limited to patches.** From 1.0.0, planned once Phase 2 is stable, MINOR updates are allowed too.
4. **The Ed25519 release signing key stays offline.** The owner signs each release by hand; CI never holds the key.
5. **Updates come from public GitHub Releases**, with a configurable mirror for closed networks.
6. **Flavor 2 runs one data plane per host.** More capacity, or upgrades without interruption, means Flavor 3.
7. **Edge nodes keep an encrypted copy of their last configuration** by default, so they can restart while the control plane is down. `F12_KEEP_SETTINGS=false` turns it off (changed on 2026-12-24).

## Sources

- Envoy v1.40.2: [dynamic modules](https://github.com/envoyproxy/envoy/blob/v1.40.2/docs/root/intro/arch_overview/advanced/dynamic_modules.rst), [module config](https://github.com/envoyproxy/envoy/blob/v1.40.2/api/envoy/extensions/dynamic_modules/v3/dynamic_modules.proto), [routes](https://github.com/envoyproxy/envoy/blob/v1.40.2/api/envoy/config/route/v3/route_components.proto), [clusters](https://github.com/envoyproxy/envoy/blob/v1.40.2/api/envoy/config/cluster/v3/cluster.proto), [health checks](https://github.com/envoyproxy/envoy/blob/v1.40.2/api/envoy/config/core/v3/health_check.proto), [router.cc](https://github.com/envoyproxy/envoy/blob/v1.40.2/source/common/router/router.cc)
- [Built On Envoy WAF module](https://github.com/tetratelabs/built-on-envoy/tree/main/extensions/composer/waf) and [packaging notes](https://builtonenvoy.io/docs/packaging-prod/)
- [Coraza](https://github.com/corazawaf/coraza), [CRS releases](https://github.com/coreruleset/coreruleset/releases), [NPMplus](https://github.com/ZoeyVid/NPMplus)
