// Fills an empty F12 through its API: the administrator, the certificate, and a site for every app.
import https from 'node:https';
import { administrator, apps, hostOf } from './world.mjs';

let cookie = '';
function call(method, path, body) {
  return new Promise((done, failed) => {
    // F12 made this certificate itself, a moment ago in the container next door.
    // nosemgrep: bypass-tls-verification
    const request = https.request(`https://control:8181/api/v1/${path}`, { method, rejectUnauthorized: false, headers: { cookie, 'content-type': 'application/json' } }, async (response) => {
      cookie = response.headers['set-cookie']?.map((c) => c.split(';')[0]).join('; ') ?? cookie;
      const text = (await response.toArray()).join('');
      if (response.statusCode < 300) done(text && JSON.parse(text));
      else failed(new Error(`${method} ${path}: ${response.statusCode} ${text}`));
    });
    request.on('error', failed).end(body && JSON.stringify(body));
  });
}
const object = (kind, id, body) => ({ kind, id, version: 0, body: { id, ...body } });

await call('POST', 'setup', { token: process.env.SETUP_CODE, view: 'quick', ...administrator });
await call('POST', 'certificates/import', { chain: process.env.CHAIN, key: process.env.KEY });
const draft = await call('GET', 'draft');
const settings = draft.find((o) => o.kind === 'settings');
await call('PUT', 'draft', [
  { kind: 'settings', id: settings?.id ?? 'settings', version: settings?.version ?? 0, body: { http3: true, publicHttpsPort: 443, ...settings?.body, tryForSecs: 2, trustedProxies: ['192.0.2.50/32'] } },
  object('monitors', 'health', { name: 'Health page', kind: 'http', method: 'GET', path: '/health', statuses: '200', intervalSecs: 5, timeoutSecs: 2, rise: 1, fall: 3 }),
  ...apps.flatMap((app) => [
    object('pools', app.id, { name: app.name, algorithm: 'round_robin', monitorId: 'health',
      members: Array.from({ length: app.servers }, (_, i) => ({ address: '192.0.2.20', port: app.port + i * 100, weight: 1, group: 0, state: 'enabled' })) }),
    object('sites', app.id, { name: app.name, enabled: true, kind: 'http', hostnames: [hostOf(app)], poolId: app.id, waf: { mode: app.mode } }),
  ]),
]);
await call('POST', 'publish', { comment: 'The first sites' });
console.log('F12 has its first settings');
