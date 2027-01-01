# F12

A self-hosted reverse proxy and web application firewall in one. F12 puts a web interface on a standard
[Envoy](https://www.envoyproxy.io), looks after your certificates, and blocks attacks with [Coraza](https://coraza.io) and the OWASP
Core Rule Set. Run it as one container at home, or as several hosts that take over from each other.

> **F12 is young.** Every change is tested, but only a few people use it so far. Run it beside what you have, and switch when you
> trust it.

- **Certificates** from Let's Encrypt over DNS-01 with many DNS providers, also wildcards, or from F12's own authority for your network, renewed by themselves
- **Load balancing** with health checks, weights and standby servers
- **Attack filter** for each site, which first learns what is normal and then blocks. It knows Nextcloud and Git
- **Known attackers** stay out with a list from CrowdSec, and F12 shows who and why
- **Sign-in** in front of any app, with OpenID Connect
- **High availability:** two hosts share one address, and one takes over when the other fails
- **Figures over time:** traffic, attacks and what F12 itself needs, for 90 days, or in Prometheus and Grafana
- **Safe changes:** review, publish, go back. Signed updates that undo themselves if they fail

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
<td><b>Several hosts:</b> see who carries the traffic, and take one out of service before you update its machine.<br><img src="docs/media/hosts.gif" alt="Taking a host out of service and back, while the picture of the traffic follows"></td>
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
curl -fsSLO https://raw.githubusercontent.com/roobir/f12/v0.1.10/deploy/aio/compose.yaml
docker compose up -d
docker compose exec f12 f12 setup-code   # the one-time code for the first sign-in
```

Then open `https://<host>:8181` and enter the code. The browser warns once, because F12 made this certificate itself. Do not open
port 8181 to the internet, and **back up `/data`**: it holds the settings, the certificates and the encryption key.

For **Proxmox**, **Podman** and **k3s** there are one-line installers: see [scripts.npf.network](https://scripts.npf.network/#f12).
The container on Proxmox has no password: get into it with `pct enter ID` on the Proxmox host.

## Update

Most updates install from **System > Check for updates**, without interrupting traffic. When Envoy or the attack filter itself is new, as in
0.1.1, F12 says that it needs a new image. That **interrupts your sites for a moment**:

| Installed with | Update |
|---|---|
| Docker Compose | `docker compose pull && docker compose up -d` |
| Proxmox | `bash -c "$(curl -fsSL https://github.com/roobir/f12/releases/latest/download/f12-lxc.sh)" f12-lxc refresh ID` |
| An installer from scripts.npf.network | Run the same command again |

With two hosts, choose **Take out of service** for one under **Hosts**, update it, choose **Back in service**, and then do the other.

## Guides

| Guide | About |
|---|---|
| [Endpoints](docs/endpoints.md) | Say what an app answers to, and refuse everything else: OpenAPI import, learning from traffic, JSON schemas |
| [The attack filter](docs/attack-filter.md) | Learning, blocking, false alarms, support IDs, request limits, new rules, and what it cannot see |
| [Sign-in](docs/sign-in.md) | For administrators and for visitors of a site |
| [Syslog and SIEM](docs/syslog.md) | What F12 sends, and in which form |
| [What the filter stops](docs/filter-test.md) | Measured, with its gaps |
| [Blocking known attackers](docs/crowdsec.md) | With CrowdSec |
| [Running F12](docs/operation.md) | Settings, certificates, scripts, events, export and import |
| [More than one host](docs/hosts.md) | A pair with one address, separate proxies, PostgreSQL, load balancers, Kubernetes |
| [Proxmox](docs/proxmox.md) | F12 in an LXC container, without Docker |
| [Development](docs/development.md) | Building and testing |
| [Design](docs/phase-0-design.md) | How it works inside, and the [roadmap](docs/phase-0-design.md#12-roadmap-and-trade-offs) |

Found a vulnerability? [Report it privately](SECURITY.md).

## License

[MIT](LICENSE). F12 contains Envoy, Coraza and other software with licences of their own: see [the notices](THIRD_PARTY_NOTICES.txt). The
virtual patches are F12's own form of rules from the [CrowdSec Hub](https://github.com/crowdsecurity/hub), under the MIT licence.

F12 is an independent project. It is not connected with, supported or endorsed by the Envoy project, the Cloud Native Computing Foundation, OWASP,
Coraza, CrowdSec, Proxmox or any other maker of a product it names. Their names belong to them, and only say what F12 contains or works with.

F12 comes without any warranty. It lowers a risk and cannot promise to stop every attack. It sends no usage data:
[what it connects to](docs/operation.md#what-it-connects-to).
