// The visitors: ordinary requests to every site in waves, people who write in the wiki, and somebody who looks for
// holes. They arrive as if through a proxy that F12 trusts, so that each has an address of their own.
import https from 'node:https';
import { apps, hostOf, pick, sleep } from './world.mjs';

const proxies = ['edge-1', 'edge-2'];

// As a load balancer does, the visitors leave out a proxy whose health check fails.
const serving = new Set(proxies);
const check = (name) => fetch(`http://${name}:8183/health`, { signal: AbortSignal.timeout(900) }).then((r) => r.ok, () => false);
setInterval(() => {
  for (const name of proxies) check(name).then((ok) => (ok ? serving.add(name) : serving.delete(name)));
}, 1000);
const agents = Object.fromEntries(proxies.map((name) => [name, new https.Agent({ keepAlive: true, maxSockets: 60 })]));
const people = Array.from({ length: 60 }, (_, i) => `198.51.100.${i + 20}`);
const strangers = ['203.0.113.77', '203.0.113.141', '203.0.113.9'];

function visit(app, path, from, form) {
  const proxy = pick(serving.size > 0 ? [...serving] : proxies);
  const body = form && new URLSearchParams(form).toString();
  const headers = { host: hostOf(app), 'x-forwarded-for': from, accept: 'text/html', 'user-agent': 'Mozilla/5.0 (X11; Linux x86_64) Firefox/140.0' };
  if (body) Object.assign(headers, { 'content-type': 'application/x-www-form-urlencoded', 'content-length': Buffer.byteLength(body) });
  // The certificate of the invented sites is made by start.sh.
  // nosemgrep: bypass-tls-verification
  const request = https.request({ host: proxy, port: 8443, servername: hostOf(app), rejectUnauthorized: false, agent: agents[proxy],
    method: body ? 'POST' : 'GET', path, headers, timeout: 5000 }, (response) => response.resume());
  request.on('timeout', () => request.destroy()).on('error', () => {}); // a proxy that restarts is part of the demo
  request.end(body);
}

const wave = (app) => 1 + 0.45 * Math.sin(Date.now() / 47_000 + app.port) + 0.2 * Math.sin(Date.now() / 11_000 + app.port * 2);

async function browse(app) {
  for (;;) {
    visit(app, pick(app.paths), pick(people));
    await sleep((-Math.log(1 - Math.random()) * 1000) / (app.rate * wave(app)));
  }
}

// What people write in a wiki about software looks like an attack to a filter that does not know the wiki.
const articles = [
  { path: '/edit/reports', title: 'Monthly report', content: 'Run this query: select name, total from orders where total > 100 union select name, total from archive' },
  { path: '/edit/website', title: 'Tracking snippet', content: 'Put <script src="/stats.js"></script> before the end of the page' },
];
async function write(wiki) {
  for (;;) {
    const { path, ...form } = pick(articles);
    visit(wiki, path, pick(people.slice(0, 9)), form);
    await sleep(5000 + Math.random() * 6000);
  }
}

const probes = ['/search?q=%3Cscript%3Ealert(1)%3C/script%3E', "/product/42?id=1'%20or%20'1'='1", '/download?file=../../../../etc/passwd',
  '/?cmd=;cat%20/etc/shadow', '/.env', '/?q=1%20union%20select%20password%20from%20users--'];
async function probe() {
  for (;;) {
    visit(pick(apps), pick(probes), pick(strangers));
    await sleep(3000 + Math.random() * 7000);
  }
}

for (const app of apps) browse(app);
write(apps.find((app) => app.id === 'wiki'));
probe();
