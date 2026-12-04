#!/usr/bin/env bash
# Tests run.sh with the stub claude in test/stub: the runner must give each
# run an isolated browser at the persona's viewport, the persona agent and
# only the browser tools, collect one report per run, and hand the directory
# to `agent-proof persona check`. The real `claude -p` walkthrough is not run
# here.
#
# Usage: AGENT_PROOF=/path/to/agent-proof runners/persona/test/run-test.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
: "${AGENT_PROOF:?set AGENT_PROOF to a built agent-proof binary}"
export AGENT_PROOF CLAUDE="$here/stub/claude"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

failures=0
fail() {
  echo "FAIL: $*"
  failures=$((failures + 1))
}

args=(--persona "$root/personas/cto-on-phone.yaml" --persona "$root/personas/keyboard-screen-reader.yaml"
  --url https://example.com/ --goal "Find the first lesson of the course" --success-kind url --success "#/block/")

# Three runs of two personas: six reports, and the repeated finding confirmed.
rc=0
"$root/runners/persona/run.sh" "${args[@]}" --runs 3 --out "$work/ok" > "$work/ok.log" 2>&1 || rc=$?
[[ "$rc" -eq 1 ]] || fail "three runs: exit $rc, want 1 (a confirmed finding); log in $work/ok.log"
count=$(find "$work/ok" -name report.json | wc -l)
[[ "$count" -eq 6 ]] || fail "want 6 reports, got $count"
grep -q 'Checked 6 persona reports' "$work/ok.log" || fail "persona check did not check the six reports"
grep -q 'Confirmed findings (U-16): 2' "$work/ok.log" || fail "want the finding confirmed once per persona"
grep -q 'reproduced in 3 runs' "$work/ok.log" || fail "want 'reproduced in 3 runs'"

phone="$work/ok/cto-on-phone/find-the-first-lesson-of-the-course/run-1"
reader="$work/ok/keyboard-screen-reader/find-the-first-lesson-of-the-course/run-1"
jq -e '.mcpServers.playwright.args | index("--isolated") != null' "$phone/mcp.json" > /dev/null || fail "browser profile is not --isolated"
jq -e '.mcpServers.playwright.args | index("390x844") != null' "$phone/mcp.json" > /dev/null || fail "phone persona does not get its viewport"
jq -e '.mcpServers.playwright.args | index("omit") == null' "$phone/mcp.json" > /dev/null || fail "phone persona must see screenshots"
jq -e '.mcpServers.playwright.args | index("omit") != null' "$reader/mcp.json" > /dev/null || fail "screen-reader persona must not get images"
for want in '--agent persona' '--tools  --restricted --strict-mcp-config' 'mcp__playwright__browser_snapshot' '--permission-mode dontAsk'; do
  grep -qF -- "$want" "$phone/stub-args.txt" || fail "claude was not called with '$want'"
done
grep -qF 'mcp__playwright__browser_evaluate' "$phone/stub-args.txt" && fail "the persona agent must not run scripts in the page"

# A run whose final message is not a report: exit 3, the others are kept.
rc=0
STUB_MODE=garbage "$root/runners/persona/run.sh" "${args[@]}" --runs 3 --out "$work/bad" > "$work/bad.log" 2>&1 || rc=$?
[[ "$rc" -eq 3 ]] || fail "garbage run: exit $rc, want 3"
grep -q '2 run(s) produced no report' "$work/bad.log" || fail "want the missing runs counted; log in $work/bad.log"
[[ -f "$work/bad/cto-on-phone/find-the-first-lesson-of-the-course/run-2/report.raw" ]] || fail "the raw answer must be kept for review"

# Usage errors exit 2.
rc=0
"$root/runners/persona/run.sh" --url https://example.com/ > /dev/null 2>&1 || rc=$?
[[ "$rc" -eq 2 ]] || fail "missing --persona: exit $rc, want 2"
rc=0
"$root/runners/persona/run.sh" "${args[@]}" --runs zero > /dev/null 2>&1 || rc=$?
[[ "$rc" -eq 2 ]] || fail "bad --runs: exit $rc, want 2"

if [[ "$failures" -gt 0 ]]; then
  echo "$failures run.sh check(s) failed"
  exit 1
fi
echo "run.sh tests passed"
