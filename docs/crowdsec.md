# Blocking known attackers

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

- **The first list** can take a few hours after CrowdSec is installed, as its shared list comes later. F12 writes an event if there is
  still no address after a day.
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
