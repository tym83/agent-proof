// Writes web-result.json (schemas/web-result.v1.json): one entry per test
// with the rule, route, viewport, theme, status, problems, signals, declared
// deviations and evidence paths. Paths are relative to the directory of
// web-result.json. Signals (conventions of principle 9) never change the
// status; the summary counts them separately.
import type { FullConfig, FullResult, Reporter, Suite, TestCase, TestResult } from '@playwright/test/reporter';
import * as fs from 'node:fs';
import * as path from 'node:path';

interface Deviation {
  selector: string;
  rule: string;
  reason: string;
}

interface Options {
  outputFile: string;
  configFile: string;
  baseURL: string;
  deviations?: Deviation[];
}

interface Signal {
  rule: string;
  message: string;
  selector?: string;
}

interface DeclaredItem {
  rule: string;
  message: string;
  selector: string;
  reason: string;
}

interface Meta {
  rule: string;
  check: string;
  route: string;
  viewport: { name: string; width: number; height: number };
  theme: string;
}

interface Entry extends Meta {
  title: string;
  status: 'pass' | 'fail' | 'skip';
  message?: string;
  problems: string[];
  ignored: { item: string; match: string; reason: string }[];
  signals: Signal[];
  declared: DeclaredItem[];
  notes: string[];
  evidence: { kind: string; path: string }[];
}

// eslint-disable-next-line no-control-regex -- matching the ESC byte of ANSI colour codes is the point
const ANSI = /\u001b\[[0-9;]*m/g;

function kindOf(contentType: string, name: string): string {
  if (contentType.startsWith('image/')) return name.includes('diff') ? 'diff' : 'screenshot';
  if (name === 'trace') return 'trace';
  if (contentType.startsWith('video/')) return 'video';
  return 'json';
}

export default class WebResultReporter implements Reporter {
  private readonly opts: Options;
  private readonly entries = new Map<string, Entry>();
  // selector + rule -> elements matched on any route (V-21 style tests)
  private readonly matched = new Map<string, number>();
  private started = new Date();
  private version = '';

  constructor(opts: Options) {
    this.opts = opts;
  }

  onBegin(config: FullConfig, _suite: Suite): void {
    this.started = new Date();
    this.version = config.version;
  }

  onTestEnd(test: TestCase, result: TestResult): void {
    const ann = test.annotations.find((a) => a.type === 'agent-proof');
    if (!ann?.description) return;
    const meta = JSON.parse(ann.description) as Meta;
    const dir = path.dirname(path.resolve(this.opts.outputFile));
    const entry: Entry = {
      ...meta,
      title: test.title,
      status: result.status === 'passed' ? 'pass' : result.status === 'skipped' ? 'skip' : 'fail',
      problems: [],
      ignored: [],
      signals: [],
      declared: [],
      notes: [],
      evidence: [],
    };
    if (result.error?.message) entry.message = result.error.message.replace(ANSI, '').split('\n')[0];
    for (const a of result.attachments) {
      if (!a.path) continue;
      entry.evidence.push({ kind: kindOf(a.contentType, a.name), path: path.relative(dir, a.path) });
      if (a.name === 'problems') {
        try {
          const p = JSON.parse(fs.readFileSync(a.path, 'utf8'));
          entry.problems = p.problems ?? [];
          entry.ignored = p.ignored ?? [];
          entry.signals = p.signals ?? [];
          entry.declared = p.declared ?? [];
          entry.notes = p.notes ?? [];
          for (const m of (p.deviationMatches ?? []) as { selector: string; rule: string; matched: number }[]) {
            const k = `${m.rule} ${m.selector}`;
            this.matched.set(k, (this.matched.get(k) ?? 0) + m.matched);
          }
        } catch {
          entry.notes.push(`problems.json could not be read: ${a.path}`);
        }
      }
    }
    if (entry.status === 'fail' && entry.problems.length === 0 && entry.message) entry.problems.push(entry.message);
    // A retried test keeps its last result.
    this.entries.set(test.id, entry);
  }

  onEnd(result: FullResult): void {
    const results = [...this.entries.values()].sort((a, b) => a.title.localeCompare(b.title));
    const count = (s: Entry['status']) => results.filter((r) => r.status === s).length;
    const ran = [...this.matched.keys()].length > 0;
    const deviations = (this.opts.deviations ?? []).map((d) => ({ ...d, matched: this.matched.get(`${d.rule} ${d.selector}`) ?? 0 }));
    // A deviation that matches nothing on any route is stale (V-21).
    const signals = ran
      ? deviations
          .filter((d) => d.matched === 0)
          .map((d) => ({ rule: 'V-21', message: `deviation "${d.selector}" (${d.rule}) matches no element on any route; remove it or fix the selector` }))
      : [];
    const doc = {
      apiVersion: 'agent-proof.dev/v1',
      kind: 'WebResult',
      baseURL: this.opts.baseURL,
      config: this.opts.configFile,
      playwrightVersion: this.version,
      startedAt: this.started.toISOString(),
      finishedAt: new Date().toISOString(),
      status: result.status === 'passed' ? 'pass' : 'fail',
      summary: {
        total: results.length,
        passed: count('pass'),
        failed: count('fail'),
        skipped: count('skip'),
        signals: results.reduce((n, r) => n + r.signals.length, 0) + signals.length,
        declared: results.reduce((n, r) => n + r.declared.length, 0),
      },
      deviations,
      signals,
      results,
    };
    fs.mkdirSync(path.dirname(this.opts.outputFile), { recursive: true });
    fs.writeFileSync(this.opts.outputFile, JSON.stringify(doc, null, 2) + '\n');
  }

  printsToStdio(): boolean {
    return false;
  }
}
