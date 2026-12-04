// Turns the verdicts of the art-director runs into one advisory report
// (principle 9, V-22), using the procedure from LLM-as-judge research:
//
// 1. Each pair (subject, reference) is judged twice per run, once with the
//    subject as image A and once as image B. When the two orders disagree on
//    an axis, the run counts as a tie on that axis (position bias).
// 2. Each model judges the pair in several runs; an axis gets the verdict
//    that a majority of runs gives, or "split" when no verdict has a
//    majority. Agreement is the share of runs that gave the majority verdict.
// 3. When several models judge, the summary keeps a verdict only where all
//    models agree; otherwise it says "models-disagree".
// 4. A finding counts only when it has a box and the same region (same axis,
//    boxes overlapping by IoU >= 0.3) appears in at least two thirds of the
//    runs of a model (V-22: a finding without a region and reproduction is
//    not reported).
//
// Usage: node aggregate.mjs <run directory>
// Reads run.json and every <reference>/<model>/run-<n>/<order>/ with
// meta.json and verdict.json; writes art-director-report.json there.
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

export const AXES = ['hierarchy', 'composition', 'typography', 'colour', 'imagery', 'craftsmanship', 'fit', 'currency'];

// side maps an image letter of one call to "subject" or "reference".
function side(meta, letter) {
  if (letter !== 'A' && letter !== 'B') return null;
  return letter === 'A' ? meta.a : meta.a === 'subject' ? 'reference' : 'subject';
}

function winnerOf(meta, w) {
  if (w === 'tie') return 'tie';
  return side(meta, w);
}

export function iou(a, b) {
  const [ax, ay, aw, ah] = a;
  const [bx, by, bw, bh] = b;
  const ix = Math.max(0, Math.min(ax + aw, bx + bw) - Math.max(ax, bx));
  const iy = Math.max(0, Math.min(ay + ah, by + bh) - Math.max(ay, by));
  const inter = ix * iy;
  const union = aw * ah + bw * bh - inter;
  return union > 0 ? inter / union : 0;
}

function validBox(b) {
  return Array.isArray(b) && b.length === 4 && b.every((n) => typeof n === 'number' && n >= 0 && n <= 1000) && b[2] > 0 && b[3] > 0;
}

// aggregate takes run.json and the calls ({meta, verdict}) and returns the report.
export function aggregate(run, calls) {
  const threshold = Math.ceil((run.runs * 2) / 3);
  const comparisons = [];
  const findings = [];
  const eraMarkers = [];
  const dropped = { noBox: 0, belowThreshold: 0 };
  const missing = calls.filter((c) => !c.verdict).map((c) => c.dir);

  for (const ref of run.references) {
    for (const model of run.models) {
      const mine = calls.filter((c) => c.verdict && c.meta.reference === ref.id && c.meta.model === model);
      for (const axis of AXES) {
        const perRun = [];
        const reasons = [];
        for (let r = 1; r <= run.runs; r++) {
          const orders = mine.filter((c) => c.meta.run === r);
          const verdicts = orders.map((c) => {
            const a = (c.verdict.axes ?? []).find((x) => x.axis === axis);
            if (a?.reason && reasons.length < 3) reasons.push(a.reason);
            return a ? winnerOf(c.meta, a.winner) : null;
          });
          if (verdicts.length < 2 || verdicts.some((v) => v === null)) perRun.push('missing');
          else perRun.push(verdicts[0] === verdicts[1] ? verdicts[0] : 'tie');
        }
        const counted = perRun.filter((v) => v !== 'missing');
        const tally = {};
        for (const v of counted) tally[v] = (tally[v] ?? 0) + 1;
        const [top, n] = Object.entries(tally).sort((a, b) => b[1] - a[1])[0] ?? ['split', 0];
        const verdict = counted.length > 0 && n > counted.length / 2 ? top : 'split';
        comparisons.push({ reference: ref.id, model, axis, verdict, agreement: counted.length ? n / counted.length : 0, perRun, reasons });
      }

      // Findings and era markers about the subject, grouped by region.
      const groups = [];
      const markers = new Map();
      for (const c of mine) {
        for (const f of c.verdict.findings ?? []) {
          if (side(c.meta, f.image) !== 'subject') continue;
          if (!validBox(f.box)) {
            dropped.noBox++;
            continue;
          }
          const g = groups.find((x) => x.axis === f.axis && iou(x.box, f.box) >= 0.3);
          if (g) {
            g.runs.add(c.meta.run);
            g.texts.push(f.text);
          } else {
            groups.push({ axis: f.axis, box: f.box, runs: new Set([c.meta.run]), texts: [f.text] });
          }
        }
        for (const m of c.verdict.eraMarkers ?? []) {
          if (side(c.meta, m.image) !== 'subject' || typeof m.marker !== 'string') continue;
          if (!validBox(m.box)) {
            dropped.noBox++;
            continue;
          }
          const key = m.marker.trim().toLowerCase();
          const e = markers.get(key) ?? { marker: m.marker.trim(), period: m.period ?? '', box: m.box, runs: new Set() };
          e.runs.add(c.meta.run);
          markers.set(key, e);
        }
      }
      for (const g of groups) {
        if (g.runs.size >= threshold) {
          findings.push({ reference: ref.id, model, axis: g.axis, box: g.box, text: g.texts[0], runs: g.runs.size });
        } else {
          dropped.belowThreshold++;
        }
      }
      for (const e of markers.values()) {
        if (e.runs.size >= threshold) eraMarkers.push({ model, marker: e.marker, period: e.period, box: e.box, runs: e.runs.size, taste: true });
        else dropped.belowThreshold++;
      }
    }
  }

  const summary = [];
  for (const ref of run.references) {
    for (const axis of AXES) {
      const vs = comparisons.filter((c) => c.reference === ref.id && c.axis === axis).map((c) => c.verdict);
      const verdict = vs.length && vs.every((v) => v === vs[0]) ? vs[0] : 'models-disagree';
      summary.push({ reference: ref.id, axis, verdict });
    }
  }

  return {
    apiVersion: 'agent-proof.dev/v1',
    kind: 'ArtDirectorReport',
    advisory: true,
    subject: run.subject,
    runs: run.runs,
    models: run.models,
    references: run.references,
    summary,
    comparisons,
    findings,
    eraMarkers,
    dropped,
    missing,
  };
}

// readCalls walks <dir>/<reference>/<model>/run-<n>/<order>/.
export function readCalls(dir) {
  const calls = [];
  const subdirs = (d) => (existsSync(d) ? readdirSync(d, { withFileTypes: true }).filter((e) => e.isDirectory()).map((e) => e.name) : []);
  for (const ref of subdirs(dir)) {
    for (const model of subdirs(join(dir, ref))) {
      for (const runDir of subdirs(join(dir, ref, model))) {
        for (const order of subdirs(join(dir, ref, model, runDir))) {
          const d = join(dir, ref, model, runDir, order);
          if (!existsSync(join(d, 'meta.json'))) continue;
          const meta = JSON.parse(readFileSync(join(d, 'meta.json'), 'utf8'));
          let verdict = null;
          if (existsSync(join(d, 'verdict.json'))) {
            try {
              verdict = JSON.parse(readFileSync(join(d, 'verdict.json'), 'utf8'));
            } catch {
              verdict = null;
            }
          }
          calls.push({ dir: d, meta, verdict });
        }
      }
    }
  }
  return calls;
}

function main() {
  const dir = process.argv[2];
  if (!dir || !existsSync(join(dir, 'run.json'))) {
    console.error('usage: node aggregate.mjs <run directory with run.json>');
    process.exit(2);
  }
  const run = JSON.parse(readFileSync(join(dir, 'run.json'), 'utf8'));
  const report = aggregate(run, readCalls(dir));
  writeFileSync(join(dir, 'art-director-report.json'), JSON.stringify(report, null, 2) + '\n');
  console.log(`Art-director judgement of ${report.subject.name} (advisory; ${report.runs} runs per order; models: ${report.models.join(', ')})`);
  for (const ref of report.references) {
    const line = report.summary.filter((s) => s.reference === ref.id).map((s) => `${s.axis} ${s.verdict}`).join(', ');
    console.log(`  against ${ref.product}: ${line}`);
  }
  console.log(`Findings reproduced in at least two thirds of the runs: ${report.findings.length}`);
  for (const f of report.findings) console.log(`  [${f.axis}] ${f.text} (box ${f.box.join(',')}, ${f.runs} runs)`);
  if (report.missing.length) console.log(`Calls without a verdict: ${report.missing.length}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) main();
