// The page checks behind U-08, U-09 and U-10. Each one returns the problems
// it found as short strings; the spec attaches them as problems.json and
// fails when the list is not empty.
import AxeBuilder from '@axe-core/playwright';
import type { Page, TestInfo } from '@playwright/test';
import * as fs from 'node:fs';
import { ignored, type Rule, type Theme, type WebConfig } from './config';

export interface Outcome {
  problems: string[];
  ignored: { item: string; match: string; reason: string }[];
}

export function newOutcome(): Outcome {
  return { problems: [], ignored: [] };
}

// add records a problem unless an ignore entry of the configuration covers it.
export function add(o: Outcome, cfg: WebConfig, rule: Rule, route: string, item: string): void {
  const e = ignored(cfg, rule, route, item);
  if (e) o.ignored.push({ item, match: e.match, reason: e.reason });
  else o.problems.push(item);
}

// WCAG 2.2 level A and AA, as U-08 names them.
export const AXE_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

// open sets the theme before any script of the page runs, then loads the
// route and waits until the network is quiet.
export async function open(page: Page, cfg: WebConfig, route: string, theme: Theme): Promise<void> {
  if (Object.keys(theme.localStorage).length > 0) {
    await page.addInitScript((storage: Record<string, string>) => {
      for (const [k, v] of Object.entries(storage)) window.localStorage.setItem(k, v);
    }, theme.localStorage);
  }
  await page.goto(route, { waitUntil: 'load' });
  await settle(page, cfg);
}

async function settle(page: Page, cfg: WebConfig): Promise<void> {
  // Some sites keep a connection open; a quiet network is a hint, not a must.
  await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
  if (cfg.settleMs > 0) await page.waitForTimeout(cfg.settleMs);
}

export async function axe(page: Page, cfg: WebConfig, route: string): Promise<{ outcome: Outcome; raw: unknown }> {
  const result = await new AxeBuilder({ page }).withTags(AXE_TAGS).analyze();
  const o = newOutcome();
  for (const v of result.violations) {
    const targets = v.nodes.slice(0, 5).map((n) => n.target.join(' ')).join(', ');
    const more = v.nodes.length > 5 ? ` and ${v.nodes.length - 5} more` : '';
    add(o, cfg, 'U-08', route, `${v.id} (${v.impact ?? 'unknown'}): ${v.help}; ${v.nodes.length} element(s): ${targets}${more}`);
  }
  return { outcome: o, raw: result.violations };
}

export async function overflow(page: Page, cfg: WebConfig, route: string): Promise<Outcome> {
  const o = newOutcome();
  const m = await page.evaluate(() => ({
    scrollWidth: document.documentElement.scrollWidth,
    innerWidth: window.innerWidth,
    widest: Array.from(document.querySelectorAll('body *'))
      .map((el) => ({ el, right: el.getBoundingClientRect().right }))
      .filter((x) => x.right > window.innerWidth + 1)
      .sort((a, b) => b.right - a.right)
      .slice(0, 3)
      .map((x) => {
        const e = x.el as HTMLElement;
        const id = e.id ? `#${e.id}` : '';
        const cls = typeof e.className === 'string' && e.className.trim() ? `.${e.className.trim().split(/\s+/).join('.')}` : '';
        return `${e.tagName.toLowerCase()}${id}${cls} ends at ${Math.round(x.right)} px`;
      }),
  }));
  if (m.scrollWidth > m.innerWidth) {
    const culprits = m.widest.length ? `; widest: ${m.widest.join('; ')}` : '';
    add(o, cfg, 'U-09', route, `horizontal scroll: scrollWidth ${m.scrollWidth} > innerWidth ${m.innerWidth}${culprits}`);
  }
  return o;
}

// watch collects console errors, uncaught exceptions and failed requests of
// the site's own origin from the moment it is called.
export function watch(page: Page, cfg: WebConfig): () => string[] {
  const origin = new URL(cfg.baseURL).origin;
  const seen: string[] = [];
  const own = (url: string) => {
    try {
      return new URL(url).origin === origin;
    } catch {
      return false;
    }
  };
  page.on('console', (msg) => {
    if (msg.type() === 'error') {
      const loc = msg.location();
      const where = loc.url ? ` (${loc.url}:${loc.lineNumber})` : '';
      seen.push(`console error: ${msg.text()}${where}`);
    }
  });
  page.on('pageerror', (err) => seen.push(`uncaught exception: ${err.message}`));
  page.on('response', (res) => {
    if (res.status() >= 400 && own(res.url())) seen.push(`HTTP ${res.status()} ${res.request().method()} ${res.url()}`);
  });
  page.on('requestfailed', (req) => {
    const why = req.failure()?.errorText ?? 'failed';
    // A navigation or a superseded preload aborts requests on purpose.
    if (own(req.url()) && !why.includes('ERR_ABORTED')) seen.push(`request failed (${why}): ${req.method()} ${req.url()}`);
  });
  return () => seen;
}

// Hosts that only serve stand-in pictures.
export const PLACEHOLDER_HOSTS = [
  'via.placeholder.com',
  'placeholder.com',
  'placehold.co',
  'placehold.it',
  'placeholdit.imgix.net',
  'dummyimage.com',
  'picsum.photos',
  'placekitten.com',
  'placebear.com',
  'loremflickr.com',
  'fakeimg.pl',
  'placeimg.com',
  'lorempixel.com',
];

const PLACEHOLDER_TEXT = [/lorem ipsum/i, /coming soon/i];

// scrollThrough scrolls to the bottom in screen-sized steps so that lazy
// images start loading, then returns to the top.
export async function scrollThrough(page: Page): Promise<void> {
  await page.evaluate(async () => {
    for (let i = 0; i < 60; i++) {
      const before = window.scrollY;
      window.scrollBy(0, window.innerHeight);
      await new Promise((r) => setTimeout(r, 100));
      if (window.scrollY === before) break;
    }
    window.scrollTo(0, 0);
  });
}

interface ImageFacts {
  src: string;
  complete: boolean;
  broken: boolean;
  naturalWidth: number;
  naturalHeight: number;
  width: number;
  height: number;
  objectFit: string;
}

export async function placeholders(page: Page, cfg: WebConfig, route: string): Promise<{ outcome: Outcome; notes: string[] }> {
  await scrollThrough(page);
  await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
  // Give images still in flight a few seconds; those that never finish count as broken.
  await page
    .waitForFunction(() => Array.from(document.images).every((img) => img.complete), undefined, { timeout: 5_000 })
    .catch(() => undefined);
  const images: ImageFacts[] = await page.evaluate(async () => {
    const out = [];
    for (const img of Array.from(document.images)) {
      let broken = !img.complete;
      if (img.complete && img.naturalWidth === 0) {
        // An SVG without intrinsic size also has naturalWidth 0 but decodes.
        broken = await img.decode().then(
          () => false,
          () => true,
        );
      }
      const box = img.getBoundingClientRect();
      out.push({
        src: img.currentSrc || img.src || '(no src)',
        complete: img.complete,
        broken,
        naturalWidth: img.naturalWidth,
        naturalHeight: img.naturalHeight,
        width: box.width,
        height: box.height,
        objectFit: getComputedStyle(img).objectFit,
      });
    }
    return out;
  });
  const o = newOutcome();
  const notes: string[] = [];
  for (const img of images) {
    const src = img.src;
    let host = '';
    try {
      host = new URL(src).hostname;
    } catch {
      host = '';
    }
    if (img.broken) add(o, cfg, 'U-10', route, `broken image (${img.complete ? 'failed to decode' : 'did not load'}): ${src}`);
    if (PLACEHOLDER_HOSTS.some((h) => host === h || host.endsWith('.' + h))) add(o, cfg, 'U-10', route, `placeholder image host ${host}: ${src}`);
    else if (/placeholder|lorem/i.test(src) && !src.startsWith('data:')) add(o, cfg, 'U-10', route, `placeholder image name: ${src}`);
    if (!img.broken && img.naturalWidth > 0 && img.naturalHeight > 0 && img.width >= 8 && img.height >= 8) {
      const natural = img.naturalWidth / img.naturalHeight;
      const rendered = img.width / img.height;
      const diff = Math.abs(rendered - natural) / natural;
      if (diff > 0.05) {
        const msg = `aspect ratio off by ${Math.round(diff * 100)}%: ${src} is ${img.naturalWidth}x${img.naturalHeight}, shown at ${Math.round(img.width)}x${Math.round(img.height)}`;
        // object-fit fill (the default) stretches the picture; cover and
        // contain keep its proportions and crop or letterbox instead.
        if (img.objectFit === 'fill') add(o, cfg, 'U-10', route, `${msg} (stretched)`);
        else notes.push(`${msg} (object-fit ${img.objectFit}, not stretched)`);
      }
    }
  }
  const text = await page.evaluate(() => document.body?.innerText ?? '');
  for (const re of PLACEHOLDER_TEXT) {
    const m = text.match(new RegExp(`.{0,40}${re.source}.{0,40}`, 'i'));
    if (m) add(o, cfg, 'U-10', route, `placeholder text /${re.source}/ in "${m[0].replace(/\s+/g, ' ').trim()}"`);
  }
  return { outcome: o, notes };
}

// record attaches the outcome as problems.json; the reporter copies it into
// web-result.json.
export async function record(testInfo: TestInfo, o: Outcome, extra: Record<string, unknown> = {}): Promise<void> {
  const file = testInfo.outputPath('problems.json');
  fs.writeFileSync(file, JSON.stringify({ problems: o.problems, ignored: o.ignored, ...extra }, null, 2));
  await testInfo.attach('problems', { path: file, contentType: 'application/json' });
}

export function message(rule: Rule, what: string, o: Outcome): string {
  return `${rule}: ${o.problems.length} ${what}:\n- ${o.problems.join('\n- ')}`;
}

// inPlaywrightImage reports whether the run is inside the official
// Playwright container (mcr.microsoft.com/playwright), where browsers live in
// /ms-playwright. Screenshot baselines are only written there, so fonts and
// rendering match CI.
export function inPlaywrightImage(): boolean {
  return process.env.PLAYWRIGHT_BROWSERS_PATH === '/ms-playwright' && fs.existsSync('/ms-playwright');
}
