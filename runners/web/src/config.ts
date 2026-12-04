// Loads and validates agent-proof-web.yaml, the configuration of the site
// check. The file is small on purpose: the base URL, the routes, the themes,
// the viewports, the checks, the style spec and the ignore list. Every ignore
// entry and every declared style deviation carries a reason, so a skipped
// finding is visible in web-result.json and in review.
import * as fs from 'node:fs';
import * as path from 'node:path';
import { parse } from 'yaml';

// Visual design rules of principle 9. Defects fail a test and can only be
// accepted through the ignore list; conventions are reported as signals,
// never fail, and are silenced by a declared deviation in the style spec.
export const DEFECT_RULES = ['V-01', 'V-02', 'V-03', 'V-04', 'V-05', 'V-06', 'V-07'] as const;
export const CONVENTION_RULES = [
  'V-08', 'V-09', 'V-10', 'V-11', 'V-12', 'V-13', 'V-14', 'V-15', 'V-16', 'V-17', 'V-18', 'V-19', 'V-20', 'V-21',
] as const;
export type DefectRule = (typeof DEFECT_RULES)[number];
export type ConventionRule = (typeof CONVENTION_RULES)[number];

export const RULES = ['U-08', 'U-09', 'U-10', 'U-12', ...DEFECT_RULES] as const;
export type Rule = (typeof RULES)[number];

export interface Route {
  path: string;
  name: string;
}

export interface Theme {
  name: string;
  colorScheme: 'light' | 'dark';
  localStorage: Record<string, string>;
}

export interface Viewport {
  name: string;
  width: number;
  height: number;
}

export interface IgnoreEntry {
  rule: Rule;
  route?: string;
  match: string;
  reason: string;
}

export interface Sweep {
  from: number;
  to: number;
  step: number;
}

export interface Checks {
  axe: boolean;
  layout: boolean;
  console: boolean;
  placeholders: boolean;
  visual: boolean;
  // V-01 to V-07: layout defects; they fail the run.
  layoutDefects: boolean;
  // V-08 to V-21: conventions; reported as signals, never failing.
  conventions: boolean;
  // Widths of the V-04 sweep; V-01, V-02, V-05 and the V-13 orphan check run at each.
  sweep: Sweep;
}

export interface Deviation {
  selector: string;
  rule: ConventionRule;
  reason: string;
}

// The style spec: the project's declared scales, palette and proportions,
// and the conventions it breaks on purpose. Every key is optional; the
// defaults are the ones principle 9 names.
export interface Style {
  declared: boolean;
  spacing: { scale: number[] | null };
  type: { scale: number[] | null; maxSizes: number; maxWeights: number; maxFamilies: number };
  measure: { min: number; max: number; hardMax: number };
  grid: { columns: number; maxWidth: number; gutter: number; margin: number } | null;
  colors: string[];
  accent: string | null;
  maxColors: number;
  proportions: number[] | null;
  deviations: Deviation[];
}

export interface WebConfig {
  file: string;
  baseURL: string;
  routes: Route[];
  themes: Theme[];
  viewports: Viewport[];
  desktop: Viewport;
  checks: Checks;
  style: Style;
  settleMs: number;
  baselineDir: string;
  ignore: IgnoreEntry[];
}

// U-09 names 390 and 360 px phones and a 1280 px desktop.
export const DEFAULT_VIEWPORTS: Viewport[] = [
  { name: 'phone-390', width: 390, height: 844 },
  { name: 'phone-360', width: 360, height: 780 },
  { name: 'desktop-1280', width: 1280, height: 800 },
];

const DEFAULT_THEMES: Theme[] = [
  { name: 'light', colorScheme: 'light', localStorage: {} },
  { name: 'dark', colorScheme: 'dark', localStorage: {} },
];

export class ConfigError extends Error {}

function fail(file: string, msg: string): never {
  throw new ConfigError(`${file}: ${msg}`);
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function checkKeys(file: string, where: string, obj: Record<string, unknown>, allowed: string[]): void {
  for (const k of Object.keys(obj)) {
    if (!allowed.includes(k)) fail(file, `${where}: unknown key "${k}" (allowed: ${allowed.join(', ')})`);
  }
}

export function routeName(p: string): string {
  const name = p
    .replace(/^\/+|\/+$/g, '')
    .replace(/[^A-Za-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  return name === '' ? 'home' : name;
}

function parseRoutes(file: string, raw: unknown): Route[] {
  if (!Array.isArray(raw) || raw.length === 0) fail(file, 'routes: want a non-empty list');
  const seen = new Set<string>();
  return raw.map((r, i) => {
    let route: Route;
    if (typeof r === 'string') {
      route = { path: r, name: routeName(r) };
    } else if (isObject(r)) {
      checkKeys(file, `routes[${i}]`, r, ['path', 'name']);
      if (typeof r.path !== 'string') fail(file, `routes[${i}].path: want a string`);
      route = { path: r.path, name: typeof r.name === 'string' ? r.name : routeName(r.path) };
    } else {
      fail(file, `routes[${i}]: want a path or {path, name}`);
    }
    if (!route.path.startsWith('/')) fail(file, `routes[${i}]: path "${route.path}" must start with /`);
    if (!/^[A-Za-z0-9._-]+$/.test(route.name)) fail(file, `routes[${i}].name "${route.name}": use letters, digits, dot, dash and underscore`);
    if (seen.has(route.name)) fail(file, `routes[${i}]: duplicate route name "${route.name}"`);
    seen.add(route.name);
    return route;
  });
}

function parseThemes(file: string, raw: unknown): Theme[] {
  if (raw === undefined) return DEFAULT_THEMES;
  if (!Array.isArray(raw) || raw.length === 0) fail(file, 'themes: want a non-empty list');
  return raw.map((t, i) => {
    if (t === 'light' || t === 'dark') return { name: t, colorScheme: t, localStorage: {} };
    if (!isObject(t)) fail(file, `themes[${i}]: want "light", "dark" or {name, colorScheme, localStorage}`);
    checkKeys(file, `themes[${i}]`, t, ['name', 'colorScheme', 'localStorage']);
    if (typeof t.name !== 'string' || !/^[a-z0-9-]+$/.test(t.name)) fail(file, `themes[${i}].name: want a lowercase name`);
    if (t.colorScheme !== 'light' && t.colorScheme !== 'dark') fail(file, `themes[${i}].colorScheme: want light or dark`);
    const storage: Record<string, string> = {};
    if (t.localStorage !== undefined) {
      if (!isObject(t.localStorage)) fail(file, `themes[${i}].localStorage: want a map of strings`);
      for (const [k, v] of Object.entries(t.localStorage)) {
        if (typeof v !== 'string') fail(file, `themes[${i}].localStorage.${k}: want a string`);
        storage[k] = v;
      }
    }
    return { name: t.name, colorScheme: t.colorScheme, localStorage: storage };
  });
}

function parseViewports(file: string, raw: unknown): Viewport[] {
  if (raw === undefined) return DEFAULT_VIEWPORTS;
  if (!Array.isArray(raw) || raw.length === 0) fail(file, 'viewports: want a non-empty list');
  const out = raw.map((v, i) => {
    if (!isObject(v)) fail(file, `viewports[${i}]: want {name, width, height}`);
    checkKeys(file, `viewports[${i}]`, v, ['name', 'width', 'height']);
    if (typeof v.name !== 'string' || !/^[a-z0-9-]+$/.test(v.name)) fail(file, `viewports[${i}].name: want a lowercase name`);
    if (!Number.isInteger(v.width) || (v.width as number) < 200) fail(file, `viewports[${i}].width: want an integer of at least 200`);
    if (!Number.isInteger(v.height) || (v.height as number) < 200) fail(file, `viewports[${i}].height: want an integer of at least 200`);
    return { name: v.name, width: v.width as number, height: v.height as number };
  });
  for (const width of [390, 360]) {
    if (!out.some((v) => v.width === width)) fail(file, `viewports: U-09 needs a viewport ${width} px wide`);
  }
  return out;
}

function parseChecks(file: string, raw: unknown): Checks {
  const checks: Checks = {
    axe: true,
    layout: true,
    console: true,
    placeholders: true,
    visual: false,
    layoutDefects: true,
    conventions: true,
    sweep: { from: 320, to: 1440, step: 40 },
  };
  if (raw === undefined) return checks;
  if (!isObject(raw)) fail(file, 'checks: want a map of booleans');
  checkKeys(file, 'checks', raw, Object.keys(checks));
  for (const [k, v] of Object.entries(raw)) {
    if (k === 'sweep') {
      if (!isObject(v)) fail(file, 'checks.sweep: want {from, to, step}');
      checkKeys(file, 'checks.sweep', v, ['from', 'to', 'step']);
      const sw = { ...checks.sweep, ...v } as Record<string, unknown>;
      for (const key of ['from', 'to', 'step']) {
        if (!Number.isInteger(sw[key]) || (sw[key] as number) < 1) fail(file, `checks.sweep.${key}: want a positive integer`);
      }
      const sweep = sw as unknown as Sweep;
      if (sweep.from < 200 || sweep.to > 4000 || sweep.from > sweep.to) fail(file, 'checks.sweep: want 200 <= from <= to <= 4000');
      if ((sweep.to - sweep.from) / sweep.step > 200) fail(file, 'checks.sweep: more than 200 widths; raise step');
      checks.sweep = sweep;
      continue;
    }
    if (typeof v !== 'boolean') fail(file, `checks.${k}: want true or false`);
    (checks as unknown as Record<string, boolean>)[k] = v;
  }
  return checks;
}

function numberList(file: string, where: string, raw: unknown): number[] {
  if (!Array.isArray(raw) || raw.length === 0 || !raw.every((n) => typeof n === 'number' && n >= 0)) {
    fail(file, `${where}: want a non-empty list of non-negative numbers`);
  }
  return [...(raw as number[])].sort((a, b) => a - b);
}

function positiveInt(file: string, where: string, raw: unknown, dflt: number): number {
  if (raw === undefined) return dflt;
  if (!Number.isInteger(raw) || (raw as number) < 1) fail(file, `${where}: want a positive integer`);
  return raw as number;
}

const HEX = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i;

// ratio parses "16:9", "4/3" or a number into width / height.
function ratio(file: string, where: string, raw: unknown): number {
  if (typeof raw === 'number' && raw > 0) return raw;
  const m = typeof raw === 'string' ? raw.match(/^\s*(\d+(?:\.\d+)?)\s*[:/]\s*(\d+(?:\.\d+)?)\s*$/) : null;
  if (!m || Number(m[2]) === 0) fail(file, `${where}: want a ratio such as "16:9" or a number`);
  return Number(m[1]) / Number(m[2]);
}

// tokenColors reads the colour tokens of a W3C Design Tokens (DTCG) file:
// every token whose $type, or the $type of a group above it, is "color" and
// whose $value is a hex string. Aliases ("{color.blue.500}") are skipped,
// since the token they point to is read anyway.
function tokenColors(file: string, tokensFile: string): string[] {
  let doc: unknown;
  try {
    doc = JSON.parse(fs.readFileSync(tokensFile, 'utf8'));
  } catch (err) {
    fail(file, `style.tokens: read ${tokensFile}: ${(err as Error).message}`);
  }
  const out: string[] = [];
  const walk = (node: unknown, type: string | undefined): void => {
    if (!isObject(node)) return;
    const t = typeof node.$type === 'string' ? node.$type : type;
    if ('$value' in node) {
      if (t === 'color' && typeof node.$value === 'string' && HEX.test(node.$value)) out.push(node.$value.toLowerCase());
      return;
    }
    for (const [k, v] of Object.entries(node)) if (!k.startsWith('$')) walk(v, t);
  };
  walk(doc, undefined);
  if (out.length === 0) fail(file, `style.tokens: ${tokensFile} has no colour tokens with a hex $value`);
  return out;
}

function parseStyle(file: string, raw: unknown): Style {
  const style: Style = {
    declared: raw !== undefined,
    spacing: { scale: null },
    type: { scale: null, maxSizes: 8, maxWeights: 3, maxFamilies: 2 },
    measure: { min: 45, max: 75, hardMax: 90 },
    grid: null,
    colors: [],
    accent: null,
    maxColors: 16,
    proportions: null,
    deviations: [],
  };
  if (raw === undefined) return style;
  if (!isObject(raw)) fail(file, 'style: want a map');
  checkKeys(file, 'style', raw, ['tokens', 'spacing', 'type', 'measure', 'grid', 'colors', 'accent', 'maxColors', 'proportions', 'deviations']);
  if (raw.spacing !== undefined) {
    if (!isObject(raw.spacing)) fail(file, 'style.spacing: want {scale}');
    checkKeys(file, 'style.spacing', raw.spacing, ['scale']);
    style.spacing.scale = numberList(file, 'style.spacing.scale', raw.spacing.scale);
  }
  if (raw.type !== undefined) {
    if (!isObject(raw.type)) fail(file, 'style.type: want {scale, maxSizes, maxWeights, maxFamilies}');
    checkKeys(file, 'style.type', raw.type, ['scale', 'maxSizes', 'maxWeights', 'maxFamilies']);
    if (raw.type.scale !== undefined) style.type.scale = numberList(file, 'style.type.scale', raw.type.scale);
    style.type.maxSizes = positiveInt(file, 'style.type.maxSizes', raw.type.maxSizes, style.type.maxSizes);
    style.type.maxWeights = positiveInt(file, 'style.type.maxWeights', raw.type.maxWeights, style.type.maxWeights);
    style.type.maxFamilies = positiveInt(file, 'style.type.maxFamilies', raw.type.maxFamilies, style.type.maxFamilies);
  }
  if (raw.measure !== undefined) {
    if (!isObject(raw.measure)) fail(file, 'style.measure: want {min, max, hardMax}');
    checkKeys(file, 'style.measure', raw.measure, ['min', 'max', 'hardMax']);
    const m = { ...style.measure };
    m.min = positiveInt(file, 'style.measure.min', raw.measure.min, m.min);
    m.max = positiveInt(file, 'style.measure.max', raw.measure.max, m.max);
    m.hardMax = positiveInt(file, 'style.measure.hardMax', raw.measure.hardMax, m.hardMax);
    if (!(m.min < m.max && m.max <= m.hardMax)) fail(file, 'style.measure: want min < max <= hardMax');
    style.measure = m;
  }
  if (raw.grid !== undefined) {
    if (!isObject(raw.grid)) fail(file, 'style.grid: want {columns, maxWidth, gutter, margin}');
    checkKeys(file, 'style.grid', raw.grid, ['columns', 'maxWidth', 'gutter', 'margin']);
    style.grid = {
      columns: positiveInt(file, 'style.grid.columns', raw.grid.columns, 12),
      maxWidth: positiveInt(file, 'style.grid.maxWidth', raw.grid.maxWidth, 1200),
      gutter: positiveInt(file, 'style.grid.gutter', raw.grid.gutter, 24),
      margin: positiveInt(file, 'style.grid.margin', raw.grid.margin, 16),
    };
  }
  if (raw.colors !== undefined) {
    if (!Array.isArray(raw.colors) || !raw.colors.every((c) => typeof c === 'string' && HEX.test(c))) {
      fail(file, 'style.colors: want a list of hex colours such as "#0b57d0"');
    }
    style.colors.push(...(raw.colors as string[]).map((c) => c.toLowerCase()));
  }
  if (raw.tokens !== undefined) {
    if (typeof raw.tokens !== 'string') fail(file, 'style.tokens: want the path of a DTCG tokens file');
    style.colors.push(...tokenColors(file, path.resolve(path.dirname(file), raw.tokens)));
  }
  if (raw.accent !== undefined) {
    if (typeof raw.accent !== 'string' || !HEX.test(raw.accent)) fail(file, 'style.accent: want a hex colour');
    style.accent = raw.accent.toLowerCase();
  }
  style.maxColors = positiveInt(file, 'style.maxColors', raw.maxColors, style.maxColors);
  if (raw.proportions !== undefined) {
    if (!Array.isArray(raw.proportions) || raw.proportions.length === 0) fail(file, 'style.proportions: want a list of ratios');
    style.proportions = raw.proportions.map((r, i) => ratio(file, `style.proportions[${i}]`, r));
  }
  if (raw.deviations !== undefined) {
    if (!Array.isArray(raw.deviations)) fail(file, 'style.deviations: want a list');
    style.deviations = raw.deviations.map((d, i) => {
      const where = `style.deviations[${i}]`;
      if (!isObject(d)) fail(file, `${where}: want {selector, rule, reason}`);
      checkKeys(file, where, d, ['selector', 'rule', 'reason']);
      if (typeof d.selector !== 'string' || d.selector.trim() === '') fail(file, `${where}.selector: want a CSS selector`);
      if (DEFECT_RULES.includes(d.rule as DefectRule)) {
        fail(file, `${where}.rule: ${String(d.rule)} is a defect and cannot be declared as a deviation; accept a single finding with an ignore entry and a reason instead`);
      }
      if (!CONVENTION_RULES.includes(d.rule as ConventionRule)) fail(file, `${where}.rule: want one of ${CONVENTION_RULES.join(', ')}`);
      if (typeof d.reason !== 'string' || d.reason.trim().length < 10) fail(file, `${where}.reason: say why the page breaks the convention, in at least 10 characters`);
      return { selector: d.selector, rule: d.rule as ConventionRule, reason: d.reason };
    });
  }
  return style;
}

function parseIgnore(file: string, raw: unknown): IgnoreEntry[] {
  if (raw === undefined) return [];
  if (!Array.isArray(raw)) fail(file, 'ignore: want a list');
  return raw.map((e, i) => {
    if (!isObject(e)) fail(file, `ignore[${i}]: want {rule, route, match, reason}`);
    checkKeys(file, `ignore[${i}]`, e, ['rule', 'route', 'match', 'reason']);
    if (!RULES.includes(e.rule as Rule)) fail(file, `ignore[${i}].rule: want one of ${RULES.join(', ')}`);
    if (e.route !== undefined && typeof e.route !== 'string') fail(file, `ignore[${i}].route: want a route path`);
    if (typeof e.match !== 'string' || e.match === '') fail(file, `ignore[${i}].match: want a non-empty string`);
    if (typeof e.reason !== 'string' || e.reason.trim().length < 10) {
      fail(file, `ignore[${i}].reason: say why the finding is accepted, in at least 10 characters`);
    }
    return { rule: e.rule as Rule, route: e.route as string | undefined, match: e.match, reason: e.reason };
  });
}

// configPath returns the path of the configuration: $AGENT_PROOF_WEB_CONFIG,
// else agent-proof-web.yaml in the current directory.
export function configPath(): string {
  return path.resolve(process.env.AGENT_PROOF_WEB_CONFIG || 'agent-proof-web.yaml');
}

// outDir is where the reports go: $AGENT_PROOF_WEB_OUT, else
// agent-proof-web/ in the current directory.
export function outDir(): string {
  return path.resolve(process.env.AGENT_PROOF_WEB_OUT || 'agent-proof-web');
}

export function loadConfig(file = configPath()): WebConfig {
  let text: string;
  try {
    text = fs.readFileSync(file, 'utf8');
  } catch (err) {
    throw new ConfigError(`read ${file}: ${(err as Error).message}`);
  }
  const doc: unknown = parse(text);
  if (!isObject(doc)) fail(file, 'want a YAML map');
  checkKeys(file, 'top level', doc, ['apiVersion', 'kind', 'baseURL', 'routes', 'themes', 'viewports', 'checks', 'style', 'settleMs', 'baselineDir', 'ignore']);
  if (doc.apiVersion !== 'agent-proof.dev/v1' || doc.kind !== 'WebCheck') {
    fail(file, 'want apiVersion: agent-proof.dev/v1 and kind: WebCheck');
  }
  const baseURL = process.env.AGENT_PROOF_BASE_URL || doc.baseURL;
  if (typeof baseURL !== 'string' || !/^https?:\/\/[^/]+/.test(baseURL)) {
    fail(file, 'baseURL: want an http(s) URL, here or in $AGENT_PROOF_BASE_URL');
  }
  const settle = doc.settleMs ?? 300;
  if (!Number.isInteger(settle) || (settle as number) < 0 || (settle as number) > 10000) fail(file, 'settleMs: want 0 to 10000');
  const viewports = parseViewports(file, doc.viewports);
  const desktop = viewports.reduce((a, b) => (b.width > a.width ? b : a));
  return {
    file,
    baseURL: baseURL.replace(/\/+$/, ''),
    routes: parseRoutes(file, doc.routes),
    themes: parseThemes(file, doc.themes),
    viewports,
    desktop,
    checks: parseChecks(file, doc.checks),
    style: parseStyle(file, doc.style),
    settleMs: settle as number,
    baselineDir: path.resolve(path.dirname(file), typeof doc.baselineDir === 'string' ? doc.baselineDir : 'agent-proof-web-baselines'),
    ignore: parseIgnore(file, doc.ignore),
  };
}

// phoneViewport is the narrowest configured viewport; desktop is the widest.
export function phoneViewport(cfg: WebConfig): Viewport {
  return cfg.viewports.reduce((a, b) => (b.width < a.width ? b : a));
}

// ignored returns the ignore entry that covers an item, if any. match is a
// substring of the item (an axe rule ID, a console message, a URL).
export function ignored(cfg: WebConfig, rule: Rule, route: string, item: string): IgnoreEntry | undefined {
  return cfg.ignore.find((e) => e.rule === rule && (e.route === undefined || e.route === route) && item.includes(e.match));
}
