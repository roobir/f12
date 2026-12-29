// Base images are pinned by digest, so a build always uses the same ones. Their makers build the same tag again when
// Debian or Alpine closes a gap. This compares the pins with what the tags mean now.
// Usage: node scripts/pin-images.mjs [--write], before every release; --write replaces the pins in the Dockerfile.
import { readFileSync, writeFileSync } from 'node:fs';

const path = new URL('../deploy/docker/Dockerfile', import.meta.url);
const file = readFileSync(path, 'utf8');
const accept = ['application/vnd.oci.image.index.v1+json', 'application/vnd.docker.distribution.manifest.list.v2+json'].join(', ');

async function get(url, options) {
  const answer = await fetch(url, { ...options, signal: AbortSignal.timeout(30_000) });
  if (!answer.ok) throw new Error(`${new URL(url).host} answers ${answer.status}`);
  return answer;
}

/** What a tag means now. Docker Hub wants a token, also for public images; gcr.io does not. */
async function digest(image) {
  const [name, tag] = image.split(':');
  const google = name.startsWith('gcr.io/');
  const repo = google ? name.slice('gcr.io/'.length) : name.includes('/') ? name : `library/${name}`;
  const headers = { accept };
  if (!google) {
    const token = await get(`https://auth.docker.io/token?service=registry.docker.io&scope=repository:${repo}:pull`);
    headers.authorization = `Bearer ${(await token.json()).token}`;
  }
  const host = google ? 'gcr.io' : 'registry-1.docker.io';
  return (await get(`https://${host}/v2/${repo}/manifests/${tag}`, { method: 'HEAD', headers })).headers.get('docker-content-digest');
}

let next = file;
for (const [, image, pinned] of file.matchAll(/^FROM (?:--platform=\S+ )?(\S+)@(sha256:[0-9a-f]{64})/gm)) {
  const now = await digest(image);
  if (!/^sha256:[0-9a-f]{64}$/.test(now ?? '')) throw new Error(`${image}: no digest`);
  console.log(`${now === pinned ? 'ok   ' : 'NEWER'} ${image}`);
  next = next.replaceAll(`${image}@${pinned}`, `${image}@${now}`);
}
if (next !== file && process.argv.includes('--write')) {
  writeFileSync(path, next);
  console.log('The Dockerfile has the new pins. Build and test it before you commit.');
}
