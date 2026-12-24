// Takes the screenshots the art-director judgement compares (principle 9,
// V-22): the first screen and the full page of each URL at each width, in
// the light theme, after the network is quiet. Writes captured.json with the
// URL, the width and the time of every picture, so a frozen set says when it
// was taken. For references it also copies their metadata (product, site
// types, date chosen), which runners/art-director/run.sh reads from there.
//
// Usage:
//   node src/capture.mjs --out <dir> --url <url> --name <id> [--widths 360,1280]
//   node src/capture.mjs --out <dir> --references ../art-director/references.yaml [--widths 360,1280]
//
// Files: <dir>/<id>-<width>.png (first screen) and <dir>/<id>-<width>-full.png.
import { chromium } from '@playwright/test';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { parse } from 'yaml';

function args(argv) {
  const o = { widths: '360,1280' };
  for (let i = 0; i < argv.length; i += 2) {
    const k = argv[i].replace(/^--/, '');
    if (!['out', 'url', 'name', 'widths', 'references'].includes(k) || argv[i + 1] === undefined) {
      console.error(`capture.mjs: unknown or incomplete argument ${argv[i]}`);
      process.exit(2);
    }
    o[k] = argv[i + 1];
  }
  return o;
}

const o = args(process.argv.slice(2));
if (!o.out || !(o.references || (o.url && o.name))) {
  console.error('usage: capture.mjs --out <dir> (--url <url> --name <id> | --references <file>) [--widths 360,1280]');
  process.exit(2);
}
const widths = o.widths.split(',').map(Number);
if (widths.some((w) => !Number.isInteger(w) || w < 200)) {
  console.error('capture.mjs: --widths must be integers of at least 200');
  process.exit(2);
}
let targets = [];
if (o.references) {
  const doc = parse(readFileSync(o.references, 'utf8'));
  targets = doc.references.map((r) => ({
    id: r.id,
    url: r.url,
    product: r.product,
    siteTypes: r.siteTypes ?? [],
    chosen: String(r.chosen),
  }));
} else {
  if (!/^[a-z0-9-]+$/.test(o.name)) {
    console.error('capture.mjs: --name must be lowercase letters, digits and dashes');
    process.exit(2);
  }
  targets = [{ id: o.name, url: o.url }];
}

// A cookie banner covers part of the first screen on most product sites, and
// the judge would compare the banner instead of the design. The banner is
// removed from the page without answering it, so no consent is given.
async function hideCookieBanners(page) {
  await page.evaluate(() => {
    for (const id of ['CybotCookiebotDialog', 'onetrust-consent-sdk', 'onetrust-banner-sdk']) document.getElementById(id)?.remove();
    for (const el of document.querySelectorAll('body *')) {
      const { position } = getComputedStyle(el);
      if ((position === 'fixed' || position === 'sticky') && /cookie/i.test(el.textContent ?? '') && el.getBoundingClientRect().height < 600) el.remove();
    }
  });
  await page.waitForTimeout(300);
}

mkdirSync(o.out, { recursive: true });
const browser = await chromium.launch();
const captured = [];
let failed = 0;
for (const t of targets) {
  for (const width of widths) {
    const height = width < 600 ? 780 : 800;
    const context = await browser.newContext({ viewport: { width, height }, colorScheme: 'light' });
    const page = await context.newPage();
    try {
      await page.goto(t.url, { waitUntil: 'load', timeout: 60_000 });
      await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => undefined);
      await page.waitForTimeout(1000);
      await hideCookieBanners(page);
      const file = join(o.out, `${t.id}-${width}.png`);
      await page.screenshot({ path: file, animations: 'disabled' });
      await page.screenshot({ path: join(o.out, `${t.id}-${width}-full.png`), fullPage: true, animations: 'disabled' });
      captured.push({ ...t, width, height, file: `${t.id}-${width}.png`, at: new Date().toISOString() });
      console.log(`captured ${t.id} at ${width} px`);
    } catch (err) {
      failed++;
      console.error(`capture.mjs: ${t.url} at ${width} px: ${err.message.split('\n')[0]}`);
    } finally {
      await context.close();
    }
  }
}
await browser.close();
writeFileSync(join(o.out, 'captured.json'), JSON.stringify({ captured }, null, 2) + '\n');
process.exit(failed ? 1 : 0);
