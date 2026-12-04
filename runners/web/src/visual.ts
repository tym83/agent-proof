// The visual design checks of principle 9 (rules V-01 to V-21), the Node half.
// Defects (V-01 to V-07) fail their test; conventions (V-08 to V-21) are
// recorded as signals and never fail. A convention item on an element that
// a declared deviation of the style spec covers goes to "declared" instead.
//
// The measurements run in the page (src/visual-page.ts). Here the results
// are merged over the widths of the sweep, matched with the configuration
// and written as problems.json for the reporter.
import type { Browser, BrowserContext, Page, TestInfo } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';
import { add, newOutcome, open, scrollThrough, type Outcome } from './checks';
import { type ConventionRule, type DefectRule, type Theme, type Viewport, type WebConfig } from './config';
import { installVisualLib, type PageItem, type PageResult, type Shift, type StyleArgs } from './visual-page';

export interface Signal {
  rule: string;
  message: string;
  selector?: string;
}

export interface Declared {
  rule: string;
  message: string;
  selector: string;
  reason: string;
}

export interface VisualOutcome extends Outcome {
  signals: Signal[];
  declared: Declared[];
  notes: string[];
}

export function newVisualOutcome(): VisualOutcome {
  return { ...newOutcome(), signals: [], declared: [], notes: [] };
}

// Cap on signal items per test, so a page with hundreds of long paragraphs
// still gives a readable report.
const MAX_ITEMS = 25;

export function styleArgs(cfg: WebConfig): StyleArgs {
  const s = cfg.style;
  return {
    spacingScale: s.spacing.scale,
    typeScale: s.type.scale,
    maxSizes: s.type.maxSizes,
    maxWeights: s.type.maxWeights,
    maxFamilies: s.type.maxFamilies,
    measure: s.measure,
    grid: s.grid,
    colors: s.colors,
    accent: s.accent,
    maxColors: s.maxColors,
    proportions: s.proportions,
  };
}

async function install(page: Page, cfg: WebConfig): Promise<void> {
  await page.evaluate(installVisualLib, cfg.style.deviations.map((d) => ({ selector: d.selector, rule: d.rule })));
}

// The page lib is reached through window.__apv; these wrappers keep the
// string names in one place.
type Lib = Record<string, (...a: unknown[]) => unknown>;
function call<T>(page: Page, fn: string, arg?: unknown): Promise<T> {
  return page.evaluate(
    ([f, a]) => ((window as unknown as { __apv: Lib }).__apv[f as string] as (x: unknown) => T)(a),
    [fn, arg] as const,
  ) as Promise<T>;
}

// settleFrame waits two animation frames, so styles from media and container
// queries and ResizeObserver callbacks have been applied after a resize.
async function settleFrame(page: Page): Promise<void> {
  await page.evaluate(() => new Promise<void>((r) => requestAnimationFrame(() => requestAnimationFrame(() => r()))));
}

export function sweepWidths(cfg: WebConfig): number[] {
  const { from, to, step } = cfg.checks.sweep;
  const out: number[] = [];
  for (let w = from; w <= to; w += step) out.push(w);
  if (out[out.length - 1] !== to) out.push(to);
  return out;
}

// ranges turns [320, 360, 400, 480] into "320–400, 480 px" for a step of 40.
export function ranges(all: number[], step: number): string {
  const widths = [...new Set(all)].sort((a, b) => a - b);
  const parts: string[] = [];
  let start = widths[0];
  let prev = widths[0];
  for (const w of [...widths.slice(1), NaN]) {
    if (w - prev === step) {
      prev = w;
      continue;
    }
    parts.push(start === prev ? `${start}` : `${start}–${prev}`);
    start = w;
    prev = w;
  }
  return parts.join(', ') + ' px';
}

export const SWEEP_CHECKS = {
  'V-01': 'overlap',
  'V-02': 'clipped',
  'V-04': 'overflow',
  'V-05': 'wraps',
  'V-13': 'orphans',
} as const;
export type SweepRule = keyof typeof SWEEP_CHECKS;

export interface SweepRuleResult {
  // key -> message and the widths it occurred at
  items: { key: string; message: string; selector?: string; dev?: number; widths: number[] }[];
  screenshot?: string;
}

export type SweepResult = Record<SweepRule, SweepRuleResult>;

// sweep loads the route once and resizes it through every width of the
// sweep, running the cheap checks at each (V-04). A full-page screenshot is
// taken at the first width where each rule finds something.
export async function sweep(browser: Browser, cfg: WebConfig, route: string, theme: Theme, shotDir: string): Promise<SweepResult> {
  const widths = sweepWidths(cfg);
  const context = await browser.newContext({ baseURL: cfg.baseURL, viewport: { width: widths[0], height: 900 }, colorScheme: theme.colorScheme });
  const result = Object.fromEntries(Object.keys(SWEEP_CHECKS).map((r) => [r, { items: [] }])) as unknown as SweepResult;
  try {
    const page = await context.newPage();
    await open(page, cfg, route, theme);
    await install(page, cfg);
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 });
      await settleFrame(page);
      for (const [rule, fn] of Object.entries(SWEEP_CHECKS) as [SweepRule, string][]) {
        const res = await call<PageResult>(page, fn);
        const all = [...res.items, ...res.declared];
        if (all.length === 0) continue;
        const r = result[rule];
        for (const it of all) {
          const known = r.items.find((x) => x.key === it.key);
          if (known) known.widths.push(width);
          else r.items.push({ ...it, widths: [width] });
        }
        if (!r.screenshot && res.items.length > 0) {
          fs.mkdirSync(shotDir, { recursive: true });
          r.screenshot = path.join(shotDir, `${rule}-${width}.png`);
          await page.screenshot({ path: r.screenshot, fullPage: true });
        }
      }
    }
  } finally {
    await context.close();
  }
  return result;
}

// sweepOutcome turns the merged sweep result of one rule into an outcome:
// problems for a defect rule (subject to the ignore list), signals for V-13.
export function sweepOutcome(cfg: WebConfig, rule: SweepRule, route: string, r: SweepRuleResult): VisualOutcome {
  const o = newVisualOutcome();
  const step = cfg.checks.sweep.step;
  for (const it of r.items) {
    const msg = `${it.message} (at ${ranges(it.widths, step)})`;
    if (rule === 'V-13') {
      if (it.dev !== undefined) o.declared.push(declared(cfg, rule, it, msg));
      else o.signals.push({ rule, message: msg, selector: it.selector });
    } else {
      add(o, cfg, rule as DefectRule, route, msg);
    }
  }
  cap(o);
  return o;
}

function declared(cfg: WebConfig, rule: string, it: PageItem, message: string): Declared {
  const d = cfg.style.deviations[it.dev as number];
  return { rule, message, selector: d?.selector ?? it.selector ?? '', reason: d?.reason ?? '' };
}

function cap(o: VisualOutcome): void {
  if (o.signals.length > MAX_ITEMS) {
    const more = o.signals.length - MAX_ITEMS;
    o.signals = o.signals.slice(0, MAX_ITEMS);
    o.notes.push(`${more} more signals of this rule are not listed`);
  }
}

// covered runs V-03 on a loaded page: interactive elements and in-page link
// targets that something else covers.
export async function covered(page: Page, cfg: WebConfig, route: string): Promise<VisualOutcome> {
  await install(page, cfg);
  const res = await call<PageResult>(page, 'covered');
  const o = newVisualOutcome();
  for (const it of res.items) add(o, cfg, 'V-03', route, it.message);
  return o;
}

// layoutShift computes the cumulative layout shift of the load (V-06) as
// web.dev defines it: the largest session window of shifts less than 1 s
// apart and at most 5 s long. Needs recordShifts as an init script.
export async function layoutShift(page: Page, cfg: WebConfig, route: string): Promise<VisualOutcome> {
  const o = newVisualOutcome();
  const shifts = await page.evaluate(() => (window as unknown as { __apShifts?: Shift[] }).__apShifts ?? null);
  if (shifts === null) {
    o.notes.push('layout shift could not be measured: the browser does not report layout-shift entries');
    return o;
  }
  let best = 0;
  let bestSources: string[] = [];
  let cur = 0;
  let curSources: string[] = [];
  let start = 0;
  let last = -Infinity;
  for (const s of shifts) {
    if (s.time - last > 1000 || s.time - start > 5000) {
      cur = 0;
      curSources = [];
      start = s.time;
    }
    cur += s.value;
    curSources.push(...s.sources);
    last = s.time;
    if (cur > best) {
      best = cur;
      bestSources = [...curSources];
    }
  }
  o.notes.push(`CLS ${best.toFixed(3)} from ${shifts.length} shifts`);
  if (best >= 0.1) {
    const who = [...new Set(bestSources)].slice(0, 5).join(', ');
    add(o, cfg, 'V-06', route, `cumulative layout shift ${best.toFixed(3)} (want below 0.1)${who ? `; moved: ${who}` : ''}`);
  }
  const bare = await page.evaluate(() =>
    Array.from(document.querySelectorAll('img, iframe, video'))
      .filter((el) => {
        const r = el.getBoundingClientRect();
        if (r.width === 0 || r.height === 0) return false;
        const hasDims = el.hasAttribute('width') && el.hasAttribute('height');
        return !hasDims && getComputedStyle(el).aspectRatio === 'auto';
      })
      .map((el) => (el as HTMLImageElement).currentSrc || (el as HTMLImageElement).src || el.tagName.toLowerCase())
      .slice(0, 10),
  );
  for (const src of bare) o.signals.push({ rule: 'V-06', message: `no width and height attributes and no aspect-ratio, so the box can move when it loads: ${src}` });
  return o;
}

interface ImageFacts {
  src: string;
  natural: [number, number];
  box: [number, number];
  fit: string;
  svg: boolean;
  bytes: number;
}

// images runs V-07: a stretched picture is a defect; a picture with too
// few pixels for the screen (blurred) or far too many (wasted bytes) is a
// signal. Run it with deviceScaleFactor 2.
export async function images(page: Page, cfg: WebConfig, route: string): Promise<VisualOutcome> {
  const o = newVisualOutcome();
  await scrollThrough(page);
  await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
  const dpr = await page.evaluate(() => window.devicePixelRatio);
  const facts: ImageFacts[] = await page.evaluate(() =>
    Array.from(document.images)
      .filter((img) => img.complete && img.naturalWidth > 0)
      .map((img) => {
        const r = img.getBoundingClientRect();
        const src = img.currentSrc || img.src;
        const entry = performance.getEntriesByName(src)[0] as PerformanceResourceTiming | undefined;
        return {
          src,
          natural: [img.naturalWidth, img.naturalHeight] as [number, number],
          box: [r.width, r.height] as [number, number],
          fit: getComputedStyle(img).objectFit,
          svg: /\.svg(\?|#|$)/i.test(src) || src.startsWith('data:image/svg'),
          bytes: entry?.encodedBodySize ?? 0,
        };
      }),
  );
  for (const f of facts) {
    const [nw, nh] = f.natural;
    const [w, h] = f.box;
    if (w < 8 || h < 8) continue;
    const diff = Math.abs(w / h - nw / nh) / (nw / nh);
    if (diff > 0.05 && f.fit === 'fill') {
      add(o, cfg, 'V-07', route, `stretched by ${Math.round(diff * 100)}%: ${f.src} is ${nw}x${nh}, shown at ${Math.round(w)}x${Math.round(h)}`);
    }
    if (f.svg || w < 48) continue;
    const need = w * dpr;
    if (nw < need * 0.9) {
      o.signals.push({ rule: 'V-07', message: `blurred at ${dpr}x: ${f.src} has ${nw} px for ${Math.round(need)} device pixels` });
    } else if (nw > need * 2.5) {
      const kb = f.bytes ? `, ${Math.round(f.bytes / 1024)} KB` : '';
      o.signals.push({ rule: 'V-07', message: `oversized: ${f.src} has ${nw} px for ${Math.round(need)} device pixels${kb}; serve a smaller variant with srcset` });
    }
  }
  return o;
}

export type ConventionResult = Record<string, PageResult & { accent?: string | null; accentShare?: number }>;

// conventions loads the route at one viewport, runs every convention
// measurement, and measures the accent's share of the first screen from a
// screenshot (V-16). The screenshot is the evidence of every convention test.
export async function conventions(
  browser: Browser,
  cfg: WebConfig,
  route: string,
  theme: Theme,
  viewport: Viewport,
  shot: string,
): Promise<ConventionResult> {
  const context = await browser.newContext({ baseURL: cfg.baseURL, viewport, colorScheme: theme.colorScheme });
  try {
    const page = await context.newPage();
    await open(page, cfg, route, theme);
    await install(page, cfg);
    const res = await call<ConventionResult>(page, 'conventions', styleArgs(cfg));
    fs.mkdirSync(path.dirname(shot), { recursive: true });
    const png = await page.screenshot({ path: shot });
    const accent = res['V-16']?.accent;
    if (accent) res['V-16'].accentShare = await colourShare(context, png, accent);
    return res;
  } finally {
    await context.close();
  }
}

// colourShare returns the share of pixels of a PNG within ΔE 0.04 (OKLab) of
// a colour. It decodes the screenshot in a blank page of the same browser,
// where no content security policy of the site applies.
async function colourShare(context: BrowserContext, png: Buffer, hexColour: string): Promise<number> {
  const page = await context.newPage();
  try {
    return await page.evaluate(
      async ([b64, colour]) => {
        const img = new Image();
        img.src = 'data:image/png;base64,' + b64;
        await img.decode();
        const c = document.createElement('canvas');
        c.width = img.naturalWidth;
        c.height = img.naturalHeight;
        const ctx = c.getContext('2d') as CanvasRenderingContext2D;
        ctx.drawImage(img, 0, 0);
        const data = ctx.getImageData(0, 0, c.width, c.height).data;
        const lab = (r: number, g: number, b: number) => {
          const lin = (v: number) => {
            const x = v / 255;
            return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
          };
          const [R, G, B] = [lin(r), lin(g), lin(b)];
          const l = Math.cbrt(0.4122214708 * R + 0.5363325363 * G + 0.0514459929 * B);
          const m = Math.cbrt(0.2119034982 * R + 0.6806995451 * G + 0.1073969566 * B);
          const s = Math.cbrt(0.0883024619 * R + 0.2817188376 * G + 0.6299787005 * B);
          return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s];
        };
        const t = lab(parseInt(colour.slice(1, 3), 16), parseInt(colour.slice(3, 5), 16), parseInt(colour.slice(5, 7), 16));
        let hit = 0;
        let total = 0;
        // Every fourth pixel in each direction is enough for an area share.
        for (let y = 0; y < c.height; y += 4) {
          for (let x = 0; x < c.width; x += 4) {
            const i = (y * c.width + x) * 4;
            const p = lab(data[i], data[i + 1], data[i + 2]);
            total++;
            if (Math.hypot(p[0] - t[0], p[1] - t[1], p[2] - t[2]) < 0.04) hit++;
          }
        }
        return total ? hit / total : 0;
      },
      [png.toString('base64'), hexColour] as const,
    );
  } finally {
    await page.close();
  }
}

// conventionOutcome turns the page result of one convention rule into signals.
export function conventionOutcome(cfg: WebConfig, rule: ConventionRule, r: ConventionResult[string] | undefined): VisualOutcome {
  const o = newVisualOutcome();
  if (!r) return o;
  for (const it of r.items) o.signals.push({ rule, message: it.message, selector: it.selector });
  for (const it of r.declared) o.declared.push(declared(cfg, rule, it, it.message));
  o.notes.push(...r.notes);
  if (rule === 'V-16' && r.accentShare !== undefined) {
    const pct = Math.round(r.accentShare * 100);
    o.notes.push(`accent covers ${pct}% of the first screen`);
    if (r.accentShare > 0.15) o.signals.push({ rule, message: `the accent ${r.accent} covers ${pct}% of the first screen (want at most 15%); keep it for actions and state` });
  }
  cap(o);
  return o;
}

// styleCheck runs V-21 on a loaded page: the style spec exists and each
// declared deviation's selector is valid. Match counts go to the reporter,
// which reports deviations that match nothing on any route.
export async function styleCheck(page: Page, cfg: WebConfig): Promise<{ outcome: VisualOutcome; matches: { selector: string; rule: string; matched: number }[] }> {
  const o = newVisualOutcome();
  if (!cfg.style.declared) {
    o.signals.push({ rule: 'V-21', message: 'agent-proof-web.yaml has no style block; the conventions use the defaults of principle 9 and no deviation is declared' });
  }
  await install(page, cfg);
  const matches = await call<{ selector: string; rule: string; matched: number; error?: string }[]>(page, 'deviationMatches');
  for (const m of matches) {
    if (m.error) o.signals.push({ rule: 'V-21', message: `deviation selector "${m.selector}" (${m.rule}) is not valid CSS: ${m.error}` });
    o.notes.push(`deviation ${m.selector} (${m.rule}): ${m.matched} element(s)`);
  }
  return { outcome: o, matches: matches.map(({ selector, rule, matched }) => ({ selector, rule, matched })) };
}

// recordVisual attaches the outcome as problems.json, like record() in
// checks.ts, with the signals and declared items.
export async function recordVisual(testInfo: TestInfo, o: VisualOutcome, extra: Record<string, unknown> = {}): Promise<void> {
  const file = testInfo.outputPath('problems.json');
  fs.writeFileSync(file, JSON.stringify({ problems: o.problems, ignored: o.ignored, signals: o.signals, declared: o.declared, notes: o.notes, ...extra }, null, 2));
  await testInfo.attach('problems', { path: file, contentType: 'application/json' });
}

// cached runs f once per key in one test run and keeps the result in a file
// under the output directory, which Playwright empties at the start of a
// run. A worker restarted after a failed test then reads the file instead of
// loading the page again.
export async function cached<T>(dir: string, key: string, f: () => Promise<T>): Promise<T> {
  const file = path.join(dir, '.visual-cache', key + '.json');
  if (fs.existsSync(file)) return JSON.parse(fs.readFileSync(file, 'utf8')) as T;
  const v = await f();
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, JSON.stringify(v));
  return v;
}
