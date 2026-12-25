// The apps behind F12: each answers with a small page after a believable time. Every server has its own port.
import { createServer } from 'node:http';
import { apps, newcomer, sleep } from './world.mjs';

const page = (name, path) => `<!doctype html><meta name="viewport" content="width=device-width"><title>${name}</title>
<body style="font:18px system-ui;margin:22vh auto;max-width:36rem;color-scheme:light dark"><h1 style="font-size:3rem;margin:0">${name}</h1><p>A page of the demo: ${path}</p>`;

for (const app of [...apps, newcomer]) {
  for (let server = 0; server < app.servers; server++) {
    createServer(async (request, response) => {
      const path = new URL(request.url, 'http://app').pathname.replace(/[^\w/.-]/g, '');
      request.resume();
      if (path !== '/health') await sleep(app.ms * (0.6 + Math.random() ** 3 * 3));
      response.writeHead(Math.random() < 0.002 && path !== '/health' ? 503 : 200, { 'content-type': 'text/html; charset=utf-8' });
      response.end(page(app.name, path));
    }).listen(app.port + server * 100);
  }
}
