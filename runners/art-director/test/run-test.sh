#!/usr/bin/env bash
# Tests run.sh with the stub claude in test/stub: each reference is judged in
# both orders in every run with the art-director agent and only the Read
# tool, the prompt carries the rubric and the instruction that a rule-breaking
# design can win but no result of the deterministic checks, and the report
# turns the position bias of the stub into ties. The real `claude -p` is not
# run here.
#
# Needs node and jq.
# Usage: runners/art-director/test/run-test.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
export CLAUDE="$here/stub/claude"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

failures=0
fail() {
  echo "FAIL: $*"
  failures=$((failures + 1))
}

mkdir -p "$work/refs"
printf 'SUBJECT' > "$work/subject.png"
for id in exercism-home khan-academy-home govuk-home; do printf 'REF %s' "$id" > "$work/refs/$id-1280.png"; done
# What capture.mjs writes: one entry per reference and width, with its metadata.
jq -n '{captured: [
  {id: "exercism-home", product: "Exercism", url: "https://exercism.org/", siteTypes: ["education"], chosen: "2026-12-04", width: 1280, at: "2026-12-04T10:00:00Z"},
  {id: "khan-academy-home", product: "Khan Academy", url: "https://www.khanacademy.org/", siteTypes: ["education"], chosen: "2026-12-04", width: 1280, at: "2026-12-04T10:00:00Z"},
  {id: "govuk-home", product: "GOV.UK", url: "https://www.gov.uk/", siteTypes: ["docs", "education"], chosen: "2026-12-04", width: 1280, at: "2026-12-04T10:00:00Z"},
  {id: "linear-home", product: "Linear", url: "https://linear.app/", siteTypes: ["devtool"], chosen: "2026-12-04", width: 1280, at: "2026-12-04T10:00:00Z"},
  {id: "exercism-home", product: "Exercism", url: "https://exercism.org/", siteTypes: ["education"], chosen: "2026-12-04", width: 360, at: "2026-12-04T10:00:00Z"}
]}' > "$work/refs/captured.json"
args=(--subject "$work/subject.png" --name "fixture page" --site-type education --reference-dir "$work/refs" --runs 3)

rc=0
"$root/runners/art-director/run.sh" "${args[@]}" --out "$work/ok" > "$work/ok.log" 2>&1 || rc=$?
[[ "$rc" -eq 0 ]] || fail "three runs: exit $rc, want 0; log in $work/ok.log"
report="$work/ok/art-director-report.json"
calls=$(find "$work/ok" -name meta.json | wc -l)
[[ "$calls" -eq 18 ]] || fail "want 3 references x 3 runs x 2 orders = 18 calls, got $calls"
jq -e '.advisory == true and (.references | length) == 3' "$report" > /dev/null || fail "report is not advisory or lacks the references"
for ref in exercism-home khan-academy-home govuk-home; do
  jq -e --arg r "$ref" '.summary[] | select(.reference == $r and .axis == "hierarchy") | .verdict == "subject"' "$report" > /dev/null ||
    fail "$ref: hierarchy must go to the subject (both orders agree)"
  jq -e --arg r "$ref" '.summary[] | select(.reference == $r and .axis == "composition") | .verdict == "tie"' "$report" > /dev/null ||
    fail "$ref: the position bias on composition must become a tie"
done
jq -e '[.findings[] | select(.axis == "craftsmanship" and .runs == 3)] | length == 3' "$report" > /dev/null || fail "want the boxed finding once per reference, seen in 3 runs"
jq -e '.dropped.noBox == 18' "$report" > /dev/null || fail "want the 18 findings without a box dropped"

dir="$work/ok/exercism-home/default/run-1"
cmp -s "$dir/subject-first/a.png" "$work/subject.png" || fail "subject-first: a.png must be the subject"
cmp -s "$dir/reference-first/b.png" "$work/subject.png" || fail "reference-first: b.png must be the subject"
for want in '--agent art-director' '--tools Read --restricted --strict-mcp-config --allowedTools Read' '--permission-mode dontAsk'; do
  grep -qF -- "$want" "$dir/subject-first/stub-args.txt" || fail "claude was not called with '$want'"
done
prompt="$dir/subject-first/stub-prompt.txt"
grep -qF 'A layout that breaks a convention on purpose and works better should win.' "$prompt" || fail "the prompt lacks the rule-breaking instruction"
grep -qF '## craftsmanship' "$prompt" || fail "the prompt lacks the rubric"
grep -qwE 'V-[0-9]{2}|signals?|web-result|subject' "$prompt" && fail "the prompt must not carry check results or say which image is the subject"

# A call whose answer is not a verdict: exit 3, the report is still written.
rc=0
STUB_MODE=garbage "$root/runners/art-director/run.sh" "${args[@]}" --out "$work/bad" > "$work/bad.log" 2>&1 || rc=$?
[[ "$rc" -eq 3 ]] || fail "garbage run: exit $rc, want 3"
grep -q '6 call(s) produced no verdict' "$work/bad.log" || fail "want the six calls of run 2 counted; log in $work/bad.log"
jq -e '(.missing | length) == 6' "$work/bad/art-director-report.json" > /dev/null || fail "the report must list the missing calls"

# --reference narrows the set to the named references.
rc=0
"$root/runners/art-director/run.sh" "${args[@]}" --runs 1 --reference govuk-home --out "$work/one" > "$work/one.log" 2>&1 || rc=$?
[[ "$rc" -eq 0 ]] || fail "--reference: exit $rc, want 0"
calls=$(find "$work/one" -name meta.json | wc -l)
[[ "$calls" -eq 2 ]] || fail "--reference govuk-home --runs 1: want 2 calls, got $calls"

# Usage errors exit 2.
rc=0
"$root/runners/art-director/run.sh" --name x > /dev/null 2>&1 || rc=$?
[[ "$rc" -eq 2 ]] || fail "missing --subject: exit $rc, want 2"
rc=0
"$root/runners/art-director/run.sh" "${args[@]}" --site-type nonexistent > /dev/null 2>&1 || rc=$?
[[ "$rc" -eq 2 ]] || fail "unknown site type: exit $rc, want 2"
rm "$work/refs/govuk-home-1280.png"
rc=0
"$root/runners/art-director/run.sh" "${args[@]}" > "$work/norefs.log" 2>&1 || rc=$?
[[ "$rc" -eq 2 ]] || fail "a missing reference screenshot: exit $rc, want 2"
grep -q 'missing reference screenshot' "$work/norefs.log" || fail "a missing reference screenshot must be named in the error"

if [[ "$failures" -gt 0 ]]; then
  echo "$failures run.sh check(s) failed"
  exit 1
fi
echo "art-director run.sh tests passed"
