# Syslog and SIEM

**Administration > Syslog** sends what happens in F12 to a log server or SIEM. It takes effect when you save it; nothing has to be
published. Only the control host sends, also for the other hosts, so the log server needs to accept one address. With two control hosts
that take turns, the one in charge sends and goes on where the other one stopped.

| What | `kind` | Message ID | On at first |
|---|---|---|---|
| Problems and news of the [event log](operation.md) | `event` | the code, such as `SITE_DOWN` | yes |
| Requests that the attack filter blocked or reported | `attack` | `ATTACK_BLOCKED`, `ATTACK_REPORTED` | yes |
| Requests of addresses that CrowdSec lists, with the attacks | `request` | `REQUEST` | yes |
| Who signed in and changed something | `audit` | `AUDIT` | yes |
| Every request to a site | `request` | `REQUEST` | no |

F12 starts with what is new when you turn it on.

## Transport

- **TLS** (usually port 6514) encrypts, and F12 checks the name and the certificate of the server. For a private authority, paste its CA
  certificate; it then replaces the public ones.
- **TCP** (usually port 514) notices an outage, but anybody on the way can read it.
- **UDP** (port 514) can lose messages without anybody noticing.

**Send test message** uses what is on the screen, also before you save it.

## Format

RFC 5424, facility `local0`, with every value as a field. Radish and labber-pve send the same way:

```
<132>1 2026-12-26T10:15:00.123Z f12-1 f12 - ATTACK_BLOCKED [f12@32473 kind="attack" result="blocked" ip="203.0.113.9" site="Shop" hostname="shop.example.com" method="GET" path="/search" score="15" rules="942100,949110" support_id="0f2c..." node="edge-1"] 203.0.113.9 blocked on Shop: SQL Injection Attack Detected via libinjection
```

JSON has the same names, one object per message. Within TCP and TLS, RFC 5424 messages start with their length (RFC 6587), and JSON
messages end with a new line.

| `kind` | Fields |
|---|---|
| `event` | `code`, `state` (`started`, `over`, `news`), `level`, `group`, `object`, `event_id` |
| `attack` | `result`, `ip`, `site`, `hostname`, `method`, `path`, `score`, `rules`, `support_id`, `node`, and `matches` if you turn it on |
| `audit` | `user`, `ip`, `action`, `target` |
| `request` | `ip`, `site`, `hostname`, `method`, `path`, `status`, `bytes`, `millis`, `user_agent`, `reason`, `crowdsec` (`blocked`, `watched`), `support_id`, `node` |

Without the export of every request, F12 sends one message a second at most for each listed address and hostname.

`node` is the host that saw it; it is missing for the control host itself. Empty fields are left out of RFC 5424 and JSON.

## What never leaves

Passwords, cookies, keys, and what follows the question mark of an address. **Matched text of attacks** adds what a rule found, which can
be what a visitor typed; F12 hides values whose names look like secrets. Addresses of visitors are personal data in many countries.

## When the server is away

- Events, attacks and the audit log wait in the database, up to 10,000 of each, and follow when the server is back. When a connection breaks,
  F12 sends the last half minute again, because nobody can tell what arrived. So a few messages can come twice, also after a crash of F12.
- Requests only wait in memory, up to 20,000 for each host. The page counts what was dropped. While F12 restarts, requests are not
  recorded; the sites keep working.
- After half a minute the problem `SYSLOG_FAILED` appears on the dashboard. The end of it is an event too, so the server learns of both.
