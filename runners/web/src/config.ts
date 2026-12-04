// Loads and validates agent-proof-web.yaml, the configuration of the site
// check. The file is small on purpose: the base URL, the routes, the themes,
// the viewports and the ignore list. Every ignore entry carries a reason, so
// a skipped finding is visible in web-result.json and in review.
import * as fs from 'node:fs';
import * as path from 'node:path';
import { parse } from 'yaml';

export const RULES = ['U-08', 'U-09', 'U-10', 'U-12'] as const;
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

export interface Checks {
  axe: boolean;
  layout: boolean;
  console: boolean;
  placeholders: boolean;
  visual: boolean;
}

export interface WebConfig {
  file: string;
  baseURL: string;
  routes: Route[];
  themes: Theme[];
  viewports: Viewport[];
  desktop: Viewport;
  checks: Checks;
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
  const checks: Checks = { axe: true, layout: true, console: true, placeholders: true, visual: false };
  if (raw === undefined) return checks;
  if (!isObject(raw)) fail(file, 'checks: want a map of booleans');
  checkKeys(file, 'checks', raw, Object.keys(checks));
  for (const [k, v] of Object.entries(raw)) {
    if (typeof v !== 'boolean') fail(file, `checks.${k}: want true or false`);
    checks[k as keyof Checks] = v;
  }
  return checks;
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
  checkKeys(file, 'top level', doc, ['apiVersion', 'kind', 'baseURL', 'routes', 'themes', 'viewports', 'checks', 'settleMs', 'baselineDir', 'ignore']);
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
    settleMs: settle as number,
    baselineDir: path.resolve(path.dirname(file), typeof doc.baselineDir === 'string' ? doc.baselineDir : 'agent-proof-web-baselines'),
    ignore: parseIgnore(file, doc.ignore),
  };
}

// ignored returns the ignore entry that covers an item, if any. match is a
// substring of the item (an axe rule ID, a console message, a URL).
export function ignored(cfg: WebConfig, rule: Rule, route: string, item: string): IgnoreEntry | undefined {
  return cfg.ignore.find((e) => e.rule === rule && (e.route === undefined || e.route === route) && item.includes(e.match));
}
