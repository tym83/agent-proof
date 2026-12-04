// Turns web-result.json into GitHub annotations (on standard output) and a
// job summary (appended to $GITHUB_STEP_SUMMARY when it is set). Failed tests
// become error annotations; signals of the design conventions (principle 9)
// go only into the summary, folded, since they never fail the run.
// Usage: node summary.mjs <web-result.json>
import { appendFileSync, readFileSync } from 'node:fs';

const result = JSON.parse(readFileSync(process.argv[2], 'utf8'));
const esc = (s) => s.replace(/%/g, '%25').replace(/\r/g, '%0D').replace(/\n/g, '%0A');
const escProp = (s) => esc(s).replace(/:/g, '%3A').replace(/,/g, '%2C');
const { passed, failed, skipped } = result.summary;
const signals = result.summary.signals ?? 0;
const declared = result.summary.declared ?? 0;
const counts = `${passed} passed, ${failed} failed, ${skipped} skipped on ${result.baseURL}; ${signals} design signals, ${declared} declared deviations.`;
const lines = [`## agent-proof site check: ${result.status}`, '', counts, ''];
for (const t of result.results.filter((r) => r.status === 'fail')) {
  const shown = t.problems.slice(0, 5);
  const more = t.problems.length > shown.length ? [`and ${t.problems.length - shown.length} more`] : [];
  console.log(`::error title=${escProp(t.title)}::${esc([...shown, ...more].join('\n'))}`);
  lines.push(`- **${t.title}**`, ...[...shown, ...more].map((p) => `  - ${p.replace(/\|/g, '\\|')}`));
}
const all = [...(result.signals ?? []).map((g) => ['run', g]), ...result.results.flatMap((t) => (t.signals ?? []).map((g) => [t.title, g]))];
if (all.length) {
  lines.push('', `<details><summary>${all.length} design signals (they never fail the run)</summary>`, '');
  for (const [title, g] of all.slice(0, 200)) lines.push(`- ${g.rule} (${title.replace(/\|/g, '\\|')}): ${g.message.replace(/\|/g, '\\|')}`);
  if (all.length > 200) lines.push(`- and ${all.length - 200} more in web-result.json`);
  lines.push('', '</details>');
}
if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, lines.join('\n') + '\n');
else console.log(lines.join('\n'));
