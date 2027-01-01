# The attack filter

New sites start **learning**: F12 reports requests that look like an attack under **Attacks**, but blocks nothing. Use
the site for a few days, choose **Allow this** on false alarms, and then set the site to **Blocking**.

An exception covers one rule, one parameter and one path unless you widen it. Events keep the matched text but hide
the values of passwords, tokens and cookies. F12 keeps them for 30 days, at most 50,000 events or 256 MB and 60 a minute
from one visitor, apart from the settings. Auditors and above can read them, because they show visitors' addresses.

## What a blocked visitor sees

A page with a **support ID** and the time, and nothing about the reason. Programs that do not ask for a page get the same as JSON.
Enter the ID under **Attacks > Find a support ID**, or in the search at the top. A letter before the ID says what kept the visitor out:

| Starts with | Kept out by |
|---|---|
| no letter | The attack filter. F12 shows the request and the rules that matched |
| `L-` | The list of CrowdSec |
| `A-` | The allowed networks of a site or rule, or the allowed groups |
| `R-` | A rule of the site that denies the address |
| `T-` | A request limit |

F12 stores the requests that the attack filter found, and the last ones of [addresses that CrowdSec lists](crowdsec.md); for the others
the letter is all it knows. Error pages of your apps, gRPC
and the answers of your own scripts stay as they are.

## Request limits

A site can limit how many requests each visitor may send, for example 300 per minute. Visitors over the limit get the
answer 429 until some of the allowance is back, which happens evenly over the time. A rule can have its own limit, such as
10 per minute for a sign-in page.

- A visitor is an IPv4 address, or a /64 network with IPv6. Behind a tunnel or another proxy, add it to the trusted proxies
  first. Otherwise all visitors have the same address and share one allowance.
- Every host counts for itself, and counting starts again when settings are published.

## New rules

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
- It reads plain text and lines of JSON (`text/plain`, `application/x-ndjson`) like a form, as many apps take JSON under any name.
  Bodies without a type are refused. More than 1000 `&` in such a text count as too many parameters.
- It does not read bodies that call themselves an image, video, archive, PDF or gRPC. The sender chooses that name, so
  an app that ignores the content type gets such a body unchecked.
- WebSocket messages and answers from the app are not read.
- Ordinary page requests take under 1 ms longer. A form or JSON of 2 KB takes about 6 to 15 ms of processor time, and
  128 KB of text about 25 ms. Level 4 takes about twice as long.
- The time grows with the number of fields, so many large forms at once can keep the processor busy. Set a **request limit** for addresses that take
  forms or JSON. It applies before the filter looks. Sites with only virtual patches are hardly affected. A later version makes this cheaper.
- The log line "using OWASP CRS" names rules built into a library that F12 does not use. **Attacks** shows the real
  version.

## From learning to blocking

The **learning report** of a site, under **Attacks**, groups what the filter found while it was learning. Tick what is normal for your
site, so that F12 makes an exception for it, and leave the rest to be blocked. **Start blocking** does both, and you publish as
always. The hints beside each finding are only that: look at the examples.

## Virtual patches

A virtual patch stops the attack on one known vulnerability, such as a CVE in WordPress or Confluence, until the app itself is updated.
**Protection > Virtual patches** lists them all, with a search and filters, and shows how often each one matched.

- Each patch is **off**, **watches** or **blocks**. New ones watch: they note a match under **Attacks** and stop nobody.
  Choose **Block these** once a few days show no harmless requests.
- A patch that blocks does so on sites whose filter is only learning, too. A site without a filter has no patches.
- **On all sites** says what patches without a decision of their own do. A site can choose something else, in the list beside it or on its own
  page. So patches can be off everywhere and block on two sites. Only a patch that you turned off by itself stays off there too.
- F12 resolves `../` and `..;/` in an address before it looks, and the app gets the resolved address. So a few patches for such tricks have
  nothing left to find: the trick is gone, and **Attacks** does not show it.
- Many attacks sit in a field of a form or of JSON. A patch looks for that field in both, in uploads, and a field of a form
  in the address too. At its address, F12 also counts as the
  attack what it cannot check: a damaged or packed body, one that calls itself a picture, one with more than 1000 fields, and one with the same
  fields that does not say that it is a form or JSON. Other addresses are not affected. What follows after the limit of the filter, 128 KB unless you changed it, passes unread here too.
- Patches without an address of their own, such as the one for Spring4Shell, or for a whole API, such as `/api/v4/`, cannot do all of this. For those, block with the full filter.
- Some carry a warning, because they also match requests that can be normal. Those only block if you choose it for that patch.
- They recognise known attacks, and often only the published form of one. **Update the app all the same.**
- New patches have their own releases, without an update of F12. The page looks for them, or takes a file without internet access.

Most come from the [CrowdSec hub](https://github.com/crowdsecurity/hub) (MIT licence). CrowdSec itself is not needed.

## Rules of F12's own

The Core Rule Set at level 1 overlooks some kinds of attacks, and higher levels stop many ordinary requests. So F12 adds a few rules, numbers
200030 to 200041: scripts that call a function in an unusual way, databases without SQL, searches in a directory (LDAP), mail servers,
templates, commands after the end of another one, and commands and SQL in headers that start with `X-`. Each looks for the form of an attack,
decides alone, and works at every level. If one stops something normal, make an exception as for any other rule.

## Attacks in base64

Some attacks hide their text in base64, and an app that decodes it gets the attack. F12 looks at parameters, cookies and the last part of the address. If they are readable text in base64, it
searches what is inside with the rules of level 1. At first it only reports what it finds, marked "(in base64)" under **Attacks**: some apps
send code or XML in this way, such as a sign-in with SAML. In a **filter profile**, set **Attacks written in base64** to count like any other when
some days show no harmless requests, or switch it off.

If you know which field is base64, say so in a [list of endpoints](endpoints.md). All rules of the site then search it, and it counts at once.

## Endpoints

The filter looks for what is bad. With a [list of endpoints](endpoints.md), a site also says what is good, and can refuse everything else.

## Apps

Their normal requests look like attacks: synchronising uses commands that websites do not have, and a stored file or a commit can
contain anything. Choose **App** in the attack filter of the site, so that you do not need exceptions for this. **Protection > Apps** lists them all, among them
WordPress, Grafana, Home Assistant, Proxmox and AI chats. Two examples:

| App | Allows | Not searched for attacks |
|---|---|---|
| Nextcloud or WebDAV | The commands of WebDAV, any name of a file under `/remote.php/dav` | Files uploaded there |
| Git | Push and pull, Git LFS, any name of a file in the source code | The content of a push or pull, and the text of the editor |

Other WebDAV servers can use the first setting too, but F12 searches their files, as it only knows the addresses of Nextcloud.

Everything else is checked as on other sites, including signing in, searching and the address of these requests. Keep the site on
**Learning** for a few days all the same, as apps inside Nextcloud can have requests of their own.

**An app of your own:** choose **Add app**, or copy a built-in one and change the copy. It says which commands, headers and fields are normal,
and which paths get their own treatment. A change goes to every site with that app when you publish. Keep what is not searched
as small as possible, and look at the site with **Test the filter** afterwards.

## Hidden steps to another folder

Every site refuses addresses such as `/open/..%2fadmin` with the answer 400, whatever the filter does. They could get past a
rule for `/open`, because some apps decode them after F12 has decided. An encoded slash in a name, such as
`group%2Fproject`, is fine.

A rule that denies a path, admits only some networks or limits requests also covers other spellings that apps may read as the same,
such as `//admin`, `/admin%2Fusers`, `/;/admin` and `/Admin`. If the rule also changes the path, those get the answer 400. This is not so for
rules with a regular expression: write that so that it covers them. Such a rule is a second line of defence; the app should ask for a password too.

## Testing the filter of a site

**Test the filter** on the page of a site sends about 200 requests through its filter: known attacks, and ordinary ones such as
a search or an upload. It uses the saved level and exceptions, also before you publish them. The app gets none of the requests, and they do not
count as attacks. It takes a few seconds of one processor. **Attacks > Test the filter** does it for all sites, one after the other.

Look at these first:

- **Your exceptions let more attacks through:** make them smaller, for one page and one field.
- **Ordinary requests that are stopped:** only matter if people do this with your app.
- **Another filter level** shows what you gain and what it costs, before you change it.

F12 does not count how often an exception is used. [How well the filter works](filter-test.md) has the result for a new site, and
what such a test cannot show.
