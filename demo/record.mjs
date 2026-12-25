// Records the animations of the README into ../docs/media/<scene>.gif: Playwright drives Chrome through the scenes
// with a visible pointer, and ffmpeg makes a GIF of each video. Needs the demo (./start.sh), Chrome and ffmpeg.
//   npm ci && npm run record           every scene, in order, on a demo that was just started
//   npm run record -- dashboard        only this one
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { chromium } from 'playwright';
import { enterprise, scenes } from './scenes.mjs';
import { administrator } from './world.mjs';

const target = path.join(import.meta.dirname, '..', 'docs', 'media');
const temporary = fs.mkdtempSync(path.join(os.tmpdir(), 'f12-demo-'));
const size = { width: 1440, height: 810 };

// A pointer that can be followed, drawn into the page.
const pointer = () =>
  document.addEventListener('DOMContentLoaded', () => {
    const dot = document.createElement('div');
    Object.assign(dot.style, { position: 'fixed', width: '18px', height: '18px', borderRadius: '50%', background: 'rgba(255,255,255,.45)', border: '2px solid #fff', boxShadow: '0 0 0 1px rgba(0,0,0,.5)', pointerEvents: 'none', zIndex: 2147483647, transform: 'translate(-50%,-50%)', left: '-40px' });
    // Dialogs are drawn above everything else, so the pointer moves into the one that is open.
    document.addEventListener('mousemove', (e) => {
      const home = document.querySelector('dialog[open]') ?? document.body;
      if (dot.parentNode !== home) home.append(dot);
      dot.style.left = `${e.clientX}px`;
      dot.style.top = `${e.clientY}px`;
    }, true);
  });

function toGif(video, name, from) {
  const filter = 'fps=10,scale=1200:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=96:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle';
  const gif = path.join(target, `${name}.gif`);
  execFileSync('ffmpeg', ['-loglevel', 'error', '-y', '-ss', String(from), '-i', video, '-vf', filter, gif]);
  console.log(`${name}: ${(fs.statSync(gif).size / 1e6).toFixed(1)} MB`);
}

const wanted = process.argv.slice(2);
const browser = await chromium.launch({ channel: 'chrome', args: ['--host-resolver-rules=MAP *.example.com 127.0.0.1'] });
fs.mkdirSync(target, { recursive: true });
try {
  for (const [name, scene] of Object.entries(scenes)) {
    if (wanted.length > 0 && !wanted.includes(name)) continue;
    const context = await browser.newContext({ baseURL: 'https://localhost:8181', ignoreHTTPSErrors: true, colorScheme: 'dark', viewport: size, recordVideo: { dir: temporary, size } });
    const answer = await context.request.post('/api/v1/session', { data: administrator });
    if (!answer.ok()) throw new Error(`Signing in: ${answer.status()}`);
    await context.request.put('/api/v1/me/view', { data: { view: enterprise.includes(name) ? 'enterprise' : 'quick' } });
    await context.addInitScript(pointer);
    const page = await context.newPage();
    const started = Date.now();
    let ready = started; // what comes before is loading, and is left out
    try {
      await scene(page, () => { ready = Date.now(); });
    } finally {
      const video = await page.video().path();
      await context.close();
      toGif(video, name, (ready - started) / 1000);
    }
  }
} finally {
  await browser.close();
  fs.rmSync(temporary, { recursive: true, force: true });
}
