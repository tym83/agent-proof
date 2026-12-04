// Tests of the aggregation rules of the art-director judgement:
// node --test runners/art-director/test/
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { aggregate, AXES, iou } from '../aggregate.mjs';

const run = (runs = 3, models = ['m1']) => ({
  subject: { name: 'subject', image: 's.png', width: 1280, siteType: 'devtool' },
  runs,
  models,
  references: [{ id: 'ref', product: 'Ref', url: 'https://example.com/', chosen: '2026-12-04' }],
});

// call builds one call; winners maps axis -> "subject" | "reference" | "tie",
// translated into image letters for the order.
function call({ run: r, order, winners = {}, model = 'm1', findings = [], markers = [] }) {
  const a = order === 'subject-first' ? 'subject' : 'reference';
  const letter = (who) => (who === 'tie' ? 'tie' : who === a ? 'A' : 'B');
  return {
    dir: `ref/${model}/run-${r}/${order}`,
    meta: { reference: 'ref', model, run: r, order, a },
    verdict: {
      axes: AXES.map((axis) => ({ axis, winner: letter(winners[axis] ?? 'tie'), scoreA: 3, scoreB: 3, reason: 'r' })),
      findings: findings.map((f) => ({ ...f, image: letter(f.who) })),
      eraMarkers: markers.map((m) => ({ ...m, image: letter(m.who) })),
    },
  };
}

const both = (r, opts = {}) => [call({ run: r, order: 'subject-first', ...opts }), call({ run: r, order: 'reference-first', ...opts })];

function comparison(report, axis, model = 'm1') {
  return report.comparisons.find((c) => c.axis === axis && c.model === model);
}

test('a verdict both orders agree on stands; disagreement is a tie', () => {
  const calls = [];
  for (const r of [1, 2, 3]) {
    calls.push(...both(r, { winners: { hierarchy: 'subject' } }));
  }
  // Position bias on composition: image A wins in every call.
  for (const c of calls) c.verdict.axes.find((x) => x.axis === 'composition').winner = 'A';
  const rep = aggregate(run(), calls);
  assert.equal(comparison(rep, 'hierarchy').verdict, 'subject');
  assert.equal(comparison(rep, 'hierarchy').agreement, 1);
  assert.deepEqual(comparison(rep, 'composition').perRun, ['tie', 'tie', 'tie']);
  assert.equal(comparison(rep, 'composition').verdict, 'tie');
});

test('the majority of runs decides; no majority is split', () => {
  const calls = [
    ...both(1, { winners: { typography: 'reference', colour: 'subject' } }),
    ...both(2, { winners: { typography: 'reference', colour: 'reference' } }),
    ...both(3, { winners: { typography: 'subject', colour: 'tie' } }),
  ];
  const rep = aggregate(run(), calls);
  assert.equal(comparison(rep, 'typography').verdict, 'reference');
  assert.ok(Math.abs(comparison(rep, 'typography').agreement - 2 / 3) < 1e-9);
  assert.equal(comparison(rep, 'colour').verdict, 'split');
});

test('a run with one order missing does not count', () => {
  const calls = [...both(1, { winners: { fit: 'subject' } }), call({ run: 2, order: 'subject-first', winners: { fit: 'reference' } })];
  const rep = aggregate(run(2), calls);
  assert.deepEqual(comparison(rep, 'fit').perRun, ['subject', 'missing']);
  assert.equal(comparison(rep, 'fit').verdict, 'subject');
});

test('models that disagree leave the summary undecided', () => {
  const calls = [
    ...[1, 2, 3].flatMap((r) => both(r, { winners: { imagery: 'subject' } })),
    ...[1, 2, 3].flatMap((r) => both(r, { model: 'm2', winners: { imagery: 'reference' } }).map((c) => ({ ...c, meta: { ...c.meta, model: 'm2' } }))),
  ];
  const rep = aggregate(run(3, ['m1', 'm2']), calls);
  assert.equal(rep.summary.find((s) => s.axis === 'imagery').verdict, 'models-disagree');
  assert.equal(rep.summary.find((s) => s.axis === 'hierarchy').verdict, 'tie');
});

test('findings need a box and two thirds of the runs', () => {
  const boxed = { who: 'subject', axis: 'craftsmanship', box: [100, 100, 200, 100], text: 'Edges differ.' };
  const shifted = { ...boxed, box: [110, 105, 200, 100] };
  const once = { who: 'subject', axis: 'colour', box: [600, 600, 100, 100], text: 'Seen once.' };
  const noBox = { who: 'subject', axis: 'typography', text: 'Feels off.' };
  const onReference = { who: 'reference', axis: 'craftsmanship', box: [0, 0, 100, 100], text: 'About the reference.' };
  const calls = [
    ...both(1, { findings: [boxed, once, noBox, onReference] }),
    ...both(2, { findings: [shifted] }),
    ...both(3, { findings: [] }),
  ];
  const rep = aggregate(run(), calls);
  assert.equal(rep.findings.length, 1);
  assert.equal(rep.findings[0].axis, 'craftsmanship');
  assert.equal(rep.findings[0].runs, 2);
  assert.equal(rep.dropped.noBox, 2);
  assert.equal(rep.dropped.belowThreshold, 1);
});

test('era markers are kept when reproduced and labelled as taste', () => {
  const m = { who: 'subject', marker: 'Long-shadow icons', period: '2013–2015', box: [0, 0, 100, 100] };
  const calls = [...both(1, { markers: [m] }), ...both(2, { markers: [{ ...m, marker: 'long-shadow icons ' }] }), ...both(3)];
  const rep = aggregate(run(), calls);
  assert.equal(rep.eraMarkers.length, 1);
  assert.equal(rep.eraMarkers[0].taste, true);
  assert.equal(rep.eraMarkers[0].runs, 2);
});

test('calls without a verdict are listed as missing', () => {
  const calls = both(1);
  calls[1].verdict = null;
  const rep = aggregate(run(1), calls);
  assert.deepEqual(rep.missing, ['ref/m1/run-1/reference-first']);
  assert.equal(comparison(rep, 'hierarchy').verdict, 'split');
});

test('iou of identical boxes is 1 and of disjoint boxes 0', () => {
  assert.equal(iou([0, 0, 10, 10], [0, 0, 10, 10]), 1);
  assert.equal(iou([0, 0, 10, 10], [20, 20, 10, 10]), 0);
});
