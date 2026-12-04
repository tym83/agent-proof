// Turns web-result.json into GitHub annotations (on standard output) and a
// job summary (appended to $GITHUB_STEP_SUMMARY when it is set).
// Usage: node summary.mjs <web-result.json>
import { appendFileSync, readFileSync } from 'node:fs';

const result = JSON.parse(readFileSync(process.argv[2], 'utf8'));
const esc = (s) => s.replace(/%/g, '%25').replace(/\r/g, '%0D').replace(/\n/g, '%0A');
const escProp = (s) => esc(s).replace(/:/g, '%3A').replace(/,/g, '%2C');
const { passed, failed, skipped } = result.summary;
const lines = [`## agent-proof site check: ${result.status}`, '', `${passed} passed, ${failed} failed, ${skipped} skipped on ${result.baseURL}.`, ''];
for (const t of result.results.filter((r) => r.status === 'fail')) {
  const shown = t.problems.slice(0, 5);
  const more = t.problems.length > shown.length ? [`and ${t.problems.length - shown.length} more`] : [];
  console.log(`::error title=${escProp(t.title)}::${esc([...shown, ...more].join('\n'))}`);
  lines.push(`- **${t.title}**`, ...[...shown, ...more].map((p) => `  - ${p.replace(/\|/g, '\\|')}`));
}
if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, lines.join('\n') + '\n');
else console.log(lines.join('\n'));
