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

## Who was kept out, and why

**Who CrowdSec kept out**, on the same page, has a line for each address and site: how many requests, when, and why the address is
listed. Open it for the last requests with their support IDs, and to see whether the address itself is listed or a whole network.

- **On Watching**, the same list shows who would have been blocked. If nobody you know is in it, it is safe to change to Blocking.
- **Never block this address** adds it to **Never block**. That counts for all sites, and works after you publish.
- **Is this address listed?** also answers for an address that never came.
- A visitor who passes on a support ID with `L-` was kept out here. Enter the ID in the search at the top. F12 keeps the last five
  requests of an address to a site in each hour, and counts the others.
- F12 keeps the list for 30 days and at most 20,000 lines, apart from the attacks. Auditors and above can read it, because addresses of
  visitors are personal data in many countries. The path is stored without what follows its question mark.
- A host with an older version of F12 blocks as well, but does not report whom.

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
- Only bans of addresses and networks count, up to 200,000 from at most 300,000 decisions. With more, the page says that some are
  missing. F12 cannot show a captcha and does not know countries.
- **Very large networks are left out**, so that a mistake in CrowdSec, or somebody who took it over, cannot close your sites to everybody. F12 blocks
  no network larger than `/8` (`/16` for IPv6), and at most a quarter of all addresses together; the largest are left out first. The page and the log
  say so.
- Sites of the type TCP or TLS passthrough are not covered.
- Turning CrowdSec on or off ends long connections, such as WebSockets, after a short while. Apps connect again by
  themselves. Changing from watching to blocking does not do this.
- F12 does not send CrowdSec what it sees, so CrowdSec cannot find new attackers in the traffic of your sites yet.
