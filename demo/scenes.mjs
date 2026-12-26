// The scenes of the tour, one per docs/media/<scene>.gif, in the order in which they build on each other. Each gets a
// page that is signed in, and calls ready() when the recording should begin. record.mjs runs them.
import { hostOf, newcomer } from './world.mjs';

const pause = (page, ms) => page.waitForTimeout(ms);
const button = (page, name) => page.getByRole('button', { name, exact: true });

/** Moves the pointer to something at a pace that can be followed. */
async function glide(page, what) {
  await what.scrollIntoViewIfNeeded();
  const box = await what.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 20 });
}

async function click(page, what, wait = 900) {
  await glide(page, what);
  await pause(page, 250);
  await what.click();
  await pause(page, wait);
}

async function type(page, what, text) {
  await click(page, what, 100);
  await what.pressSequentially(text, { delay: 45 });
  await pause(page, 300);
}

async function open(page, address, ready, wait = 1500) {
  await page.goto(address);
  await page.mouse.move(700, 420);
  await pause(page, 1500);
  ready();
  await pause(page, wait);
}

// These are recorded in the Enterprise view, which has every page in the menu.
export const enterprise = ['dashboard', 'hosts', 'versions'];

export const scenes = {
  // The start page with live traffic, then one site.
  async dashboard(page, ready) {
    await page.goto('/');
    await page.mouse.move(700, 420);
    await pause(page, 62_000); // the chart fills while the page is open
    ready();
    await pause(page, 2500);
    await glide(page, page.getByText('Requests per second'));
    await pause(page, 2000);
    await click(page, page.getByRole('link', { name: 'Shop' }).first(), 4500);
  },

  // From an app without a site to a page that visitors can open.
  async 'new-site'(page, ready) {
    await open(page, '/sites', ready, 800);
    await click(page, page.getByRole('link', { name: 'Add site' }).first());
    await type(page, page.getByLabel('Hostname', { exact: true }), hostOf(newcomer));
    await type(page, page.getByLabel('Send traffic to'), `http://192.0.2.20:${newcomer.port}`);
    await click(page, button(page, 'Add site'), 1200);
    await click(page, button(page, 'Review and publish'), 1500);
    await type(page, page.getByLabel('Comment'), 'Recipes for everybody');
    await click(page, button(page, 'Publish'), 500);
    await page.getByRole('dialog').waitFor({ state: 'hidden', timeout: 60_000 });
    await pause(page, 1800);
    await page.goto(`https://${hostOf(newcomer)}:8443/`);
    await pause(page, 2500);
  },

  // Somebody attacks and gets a page with a support ID, which tells the administrator why.
  async attack(page, ready) {
    await open(page, 'https://shop.example.com:8443/', ready, 1200);
    await page.goto('https://shop.example.com:8443/search?q=<script>alert(1)</script>');
    const id = (await page.locator('dd').first().innerText()).trim();
    await glide(page, page.locator('dd').first());
    await pause(page, 2800);
    await page.goto('/attacks');
    await pause(page, 1500);
    const search = page.getByLabel('Support ID');
    await click(page, search, 200);
    await search.fill(id);
    await pause(page, 500);
    await click(page, button(page, 'Find'), 1500);
    await glide(page, page.getByText('941100').first());
    await pause(page, 3000);
  },

  // What the filter of a new site learned: allow what is normal, block the rest.
  async learning(page, ready) {
    await open(page, '/attacks/wiki', ready, 2200);
    const normal = page.getByRole('listitem').filter({ hasText: '/edit/' });
    for (const row of await normal.all()) await click(page, row.getByText('Allow', { exact: true }), 250);
    await pause(page, 600);
    await click(page, button(page, 'Block the rest'), 1200);
    await click(page, button(page, 'Start blocking'), 2200);
    await click(page, button(page, 'Save and publish'), 500);
    await page.getByRole('dialog').waitFor({ state: 'hidden', timeout: 60_000 });
    await pause(page, 2500);
  },

  // One proxy leaves the service, for example for an update, and comes back.
  async hosts(page, ready) {
    await open(page, '/hosts', ready);
    await click(page, button(page, 'Take out of service').first(), 1800);
    await click(page, page.getByRole('dialog').getByRole('button', { name: 'Take out of service' }), 200);
    await glide(page, page.getByText('Out of service', { exact: true }).first());
    await pause(page, 1200);
    await glide(page, page.getByRole('heading', { name: 'Traffic now' }));
    await pause(page, 3500);
    await click(page, button(page, 'Back in service'), 200);
    await page.getByText('Coming back').waitFor({ state: 'hidden' });
    await pause(page, 2000);
  },

  // Every published version is kept, and any of them can come back.
  async versions(page, ready) {
    await open(page, '/history', ready, 1800);
    await click(page, button(page, 'Go back to this').first(), 1800);
    await click(page, page.getByRole('dialog').getByRole('button', { name: /^Go back to version/ }), 500);
    await page.getByRole('dialog').waitFor({ state: 'hidden', timeout: 60_000 });
    await pause(page, 2500);
  },

  // Search from anywhere, all settings of a site in the Enterprise view, and other colours.
  async views(page, ready) {
    await open(page, '/', ready, 800);
    await click(page, page.getByRole('button', { name: /^Search/ }), 500);
    await page.keyboard.type('shop', { delay: 120 });
    await pause(page, 700);
    await page.keyboard.press('Enter');
    await pause(page, 1500);
    await click(page, page.getByText('Enterprise', { exact: true }), 2500);
    await page.goto('/appearance');
    await pause(page, 900);
    for (const colours of await page.locator('label:has(input[name=theme])').all()) await click(page, colours, 1100);
    await click(page, page.getByText('Quick', { exact: true }), 800);
  },
};
