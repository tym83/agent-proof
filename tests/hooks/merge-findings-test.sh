#!/usr/bin/env bash
# Tests for plugin/skills/role-review/scripts/merge-findings.sh on recorded
# reviewer outputs in tests/hooks/testdata/merge/.
set -o pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
script="$here/../../plugin/skills/role-review/scripts/merge-findings.sh"
dir="$here/testdata/merge"
fail=0

out=$("${HOOK_BASH:-bash}" "$script" --root "$dir/repo" "$dir/security.json" "$dir/maintainer.json") || { echo "FAIL  merge exited $?"; exit 1; }

check() { # description jq-filter expected
  local got
  got=$(jq -c "$2" <<<"$out")
  if [[ "$got" = "$3" ]]; then echo "ok    $1"; else echo "FAIL  $1: got $got, want $3"; fail=1; fi
}

check "findings with a real file:line are merged into one, most severe wins" \
  '[.findings[] | select(.evidence[0].file == "internal/reconcile.go") | {severity, roles}]' \
  '[{"severity":"blocker","roles":["maintainer","security"]}]'
check "command evidence is kept and marked unverified" \
  '[.findings[] | select(.title == "Tests fail") | .evidenceStatus]' '["unverified"]'
check "findings are sorted by severity" '[.findings[].severity]' '["blocker","major"]'
check "a line that does not exist is dropped" \
  '[.dropped[] | select(.title == "Invented line") | .reason]' '["internal/reconcile.go has no line 90"]'
check "a finding without evidence is dropped" \
  '[.dropped[] | select(.title == "No evidence") | .reason]' '["no evidence"]'
check "a quote that is not near the line is dropped" \
  '[.dropped[] | select(.title == "Wrong quote") | .reason]' '["quote not found near internal/reconcile.go:1"]'
check "unknown questions are kept with their role" '[.unknown[].role]' '["security"]'

if "${HOOK_BASH:-bash}" "$script" "$dir/security.json" >/dev/null 2>&1; then
  echo "FAIL  missing --root must be a usage error"; fail=1
else
  echo "ok    missing --root is a usage error"
fi
exit "$fail"
