// Writes cmd/f12-release/envoy-notices.txt: the licences of the software inside the Envoy program. Envoy's image does not
// bring them. The list is Envoy's own, for the version in ENGINE. Run it when Envoy changes: node scripts/envoy-notices.mjs
import { readFileSync, writeFileSync } from 'node:fs';

const root = new URL('../', import.meta.url);
const version = readFileSync(new URL('ENGINE', root), 'utf8').match(/^envoy-([\d.]+)-/)[1];
const envoy = (file) => `https://raw.githubusercontent.com/envoyproxy/envoy/v${version}/${file}`;

// Only needed to build or test Envoy.
const TOOLS = /^(rules_|toolchains_|fips_|bazel|emsdk|envoy_toolshed|colm$|ragel$)/;
// Part of other builds only: the names of their extensions are not in the programs for amd64 and arm64 of the image that
// F12 uses. Look again when Envoy changes: grep -a -c 'libbpf: \|qatzip\|hyperscan' envoy
const ABSENT = new Set(['numactl', 'elfutils', 'libbpf', 'qatlib', 'qatzip', 'qat-zstd', 'uadk', 'hyperscan', 'vectorscan', 'ipp-crypto', 'openssl', 'sql-parser']);
// Where Envoy's list names no file.
const FILES = {
  dragonbox: 'jk-jeon/dragonbox LICENSE-Apache2-LLVM', fast_float: 'fastfloat/fast_float LICENSE-MIT', fp16: 'Maratyszcza/FP16 LICENSE',
  highway: 'google/highway LICENSE', liburing: 'axboe/liburing LICENSE', lz4: 'lz4/lz4 lib/LICENSE', simdutf: 'simdutf/simdutf LICENSE-MIT',
  v8: 'v8/v8 LICENSE', zstd: 'facebook/zstd LICENSE',
  'proto-processing': 'grpc-ecosystem/proto_processing_lib LICENSE',
};

async function get(url) {
  const answer = await fetch(url, { signal: AbortSignal.timeout(30_000) }).catch(() => null);
  return answer?.ok ? (await answer.text()).replaceAll('\r\n', '\n').trim() : null;
}

function entries(yaml) {
  return `\n${yaml}`.split(/\n(?=[\w.-]+:\n)/).slice(1).map((block) => {
    const one = (key) => block.match(new RegExp(`^  ${key}: "?([^"\\n]*)`, 'm'))?.[1] ?? '';
    return { key: block.match(/^\n?([\w.-]+):/)[1], name: one('project_name'), project: one('project_url'), licence: one('license'), file: one('license_url'),
      shipped: /^ {2}- (dataplane_\w+|controlplane|observability_\w+|api)$/m.test(block) };
  });
}

// Envoy builds from the Bazel registry, which adds endings of its own to the version of a project.
function refs(text) {
  const plain = text.replace(/(\.envoy|[.-]bcr(\.\d+)?)+$/g, '').replace(/\.bcr\.envoy$/, '');
  const commit = plain.match(/-\d{6,8}-([0-9a-f]{7,})$/)?.[1];
  return [...new Set([text, plain, commit].filter(Boolean))];
}

async function licenceOf(part, versions) {
  const wanted = versions.get(part.key) ?? '';
  const [, listed, rest = ''] = part.file.match(/github\.com\/([^/]+\/[^/]+)\/blob\/(.*)$/) ?? [];
  const [repo, path] = FILES[part.key]?.split(' ') ?? [listed, rest.replace(/^(.*?\{[^/]*|[^/]*)\//, '')];
  const raw = (ref, file) => `https://raw.githubusercontent.com/${repo}/${ref}/${file}`;
  for (const ref of refs(wanted)) {
    if (part.file) {
      const url = part.file.replaceAll('{version}', ref).replaceAll('{underscore_version}', ref.replaceAll('.', '_')).replace(/github\.com\/([^/]+\/[^/]+)\/blob/, 'raw.githubusercontent.com/$1');
      const text = await get(url);
      if (text) return { text, from: url };
    }
    for (const tag of repo ? [ref, `v${ref}`, `release-${ref}`] : []) {
      const text = await get(raw(tag, path));
      if (text) return { text, from: raw(tag, path) };
    }
  }
  // The newest text of the same file: better than none, and the output says so.
  const text = repo && await get(raw('HEAD', path));
  // Some projects say Apache-2.0 in each file and have no copy of the text.
  if (!text && part.licence === 'Apache-2.0') return { text: apache, from: 'Apache License 2.0, by the list of Envoy; the project has no file with it' };
  if (!text) throw new Error(`${part.key} ${wanted}: no licence text found; add it to FILES`);
  return { text, from: `${raw('HEAD', path)} (current version)` };
}

const [main, api, module, apache] = await Promise.all(['bazel/deps.yaml', 'api/bazel/deps.yaml', 'MODULE.bazel', 'LICENSE'].map((f) => get(envoy(f))));
if (!main || !api || !module || !apache) throw new Error(`Envoy ${version} has no list of its parts where it was before`);
const versions = new Map([...module.matchAll(/bazel_dep\(([^)]*)\)/g)].map(([, text]) => [text.match(/name = "([^"]+)"/)?.[1], text.match(/version = "([^"]+)"/)?.[1] ?? '']));
const parts = [...new Map(entries(`${main}\n${api}`).filter((p) => p.shipped && !TOOLS.test(p.key) && !ABSENT.has(p.key)).map((p) => [p.key, p])).values()].sort((a, b) => a.key.localeCompare(b.key, 'en'));
const found = await Promise.all(parts.map(async (p) => ({ ...p, version: versions.get(p.key) ?? '', ...await licenceOf(p, versions) })));

const texts = new Map();
for (const p of found) texts.set(p.text, [...(texts.get(p.text) ?? []), p]);
const line = '-'.repeat(80);
const list = found.map((p) => `- ${[p.name || p.key, p.version].filter(Boolean).join(' ')}  ${p.project}  [${p.licence || 'see text'}]`);
const bodies = [...texts].map(([text, users]) => `${line}\n${users.map((p) => `${p.name || p.key}: ${p.from}`).join('\n')}\n${line}\n\n${text}\n`);
writeFileSync(new URL('cmd/f12-release/envoy-notices.txt', root), `Envoy ${version} contains the software below, by Envoy's own list of its parts. Some of it may be unused in this build.\n\n${list.join('\n')}\n\n${bodies.join('\n')}`);
console.log(`${found.length} parts, ${texts.size} texts, ${found.filter((p) => p.from.endsWith('version)')).length} from the current version:`, found.filter((p) => p.from.endsWith('version)')).map((p) => p.key).join(' '));
console.log([...new Set(found.map((p) => p.licence))].join(' | '));
