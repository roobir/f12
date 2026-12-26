// Fails when Envoy, Coraza or the Core Rule Set has a newer version in the line that F12 uses. govulncheck does not know
// their security releases. Usage: node scripts/check-upstream.mjs (GITHUB_TOKEN is optional)
import { readFileSync } from 'node:fs';

const read = (name) => readFileSync(new URL(`../${name}`, import.meta.url), 'utf8');
const [, envoy, coraza] = read('ENGINE').match(/^envoy-([\d.]+)-coraza-([\d.]+)/);
const [, rules] = read('scripts/fetch-rules.sh').match(/^version=([\d.]+)$/m);

const parts = [
  { name: 'Envoy', repo: 'envoyproxy/envoy', used: envoy, line: envoy.replace(/\d+$/, '') },
  { name: 'Coraza', repo: 'corazawaf/coraza', used: coraza, line: `${coraza.split('.')[0]}.` },
  { name: 'Core Rule Set', repo: 'coreruleset/coreruleset', used: rules, line: rules.replace(/\d+$/, '') }, // long-term support
];

const compare = (a, b) => a.localeCompare(b, 'en', { numeric: true });

async function newest({ repo, line }) {
  const headers = { accept: 'application/vnd.github+json', 'user-agent': 'f12-check-upstream' };
  if (process.env.GITHUB_TOKEN) headers.authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  const answer = await fetch(`https://api.github.com/repos/${repo}/releases?per_page=100`, { headers, signal: AbortSignal.timeout(30_000) });
  if (!answer.ok) throw new Error(`${repo}: GitHub answers ${answer.status}`);
  const versions = (await answer.json()).filter((r) => !r.draft && !r.prerelease).map((r) => r.tag_name.replace(/^v/, ''))
    .filter((v) => /^[\d.]+$/.test(v) && v.startsWith(line)).sort(compare);
  if (versions.length === 0) throw new Error(`${repo}: no release ${line}x among the last 100; is the line still supported?`);
  return versions.at(-1);
}

for (const part of parts) {
  const latest = await newest(part);
  const old = compare(latest, part.used) > 0;
  console.log(`${old ? 'NEWER' : 'ok   '} ${part.name}: F12 has ${part.used}, the newest is ${latest}`);
  if (old) {
    console.log(`      https://github.com/${part.repo}/releases/tag/v${latest}`);
    process.exitCode = 1;
  }
}
