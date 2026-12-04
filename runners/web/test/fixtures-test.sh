#!/usr/bin/env bash
# Shows that every check of the site kit can fail: serves the fixture pages
# on 127.0.0.1:8765, runs the kit on each fixture configuration and compares
# web-result.json with what each fixture must produce.
#
#   clean.yaml   every test passes
#   broken.yaml  every test fails: axe in both themes, overflow at every
#                width, console, placeholders
#   ignore.yaml  passes, and the accepted items are listed under "ignored"
#
# Needs node_modules (npm ci), Chromium (npx playwright install chromium) and jq.
# Usage: runners/web/test/fixtures-test.sh [output-dir]
set -euo pipefail

kit=$(cd "$(dirname "$0")/.." && pwd)
out=${1:-$(mktemp -d)}
port=8765
mkdir -p "$out"

node "$kit/test/serve.mjs" "$kit/fixtures/site" "$port" > "$out/http.log" 2>&1 &
server=$!
trap 'kill "$server" 2> /dev/null || true' EXIT
for _ in $(seq 50); do
  if node -e 'fetch(process.argv[1]).then((r) => process.exit(r.ok ? 0 : 1), () => process.exit(1))' "http://127.0.0.1:$port/clean.html"; then break; fi
  sleep 0.1
done

failures=0
fail() {
  echo "FAIL: $*"
  failures=$((failures + 1))
}

# run <fixture> prints the exit code of the kit; the result is in $out/<fixture>.
run() {
  local name=$1 rc=0
  (cd "$kit" && AGENT_PROOF_WEB_CONFIG="fixtures/$name.yaml" AGENT_PROOF_WEB_OUT="$out/$name" \
    npx playwright test > "$out/$name.log" 2>&1) || rc=$?
  echo "$rc"
}

rc=$(run clean)
result="$out/clean/web-result.json"
[[ "$rc" -eq 0 ]] || fail "clean: kit exited $rc, want 0 (log: $out/clean.log)"
failed=$(jq -c '[.results[] | select(.status == "fail") | .title]' "$result")
total=$(jq '.summary.total' "$result")
[[ "$failed" = "[]" ]] || fail "clean: $failed failed"
[[ "$total" -eq 7 ]] || fail "clean: want 7 tests, got $total"

rc=$(run broken)
result="$out/broken/web-result.json"
[[ "$rc" -eq 1 ]] || fail "broken: kit exited $rc, want 1"
for title in \
  'U-08 axe /broken.html [light]' 'U-08 axe /broken.html [dark]' \
  'U-09 overflow /broken.html [phone-390]' 'U-09 overflow /broken.html [phone-360]' \
  'U-09 console /broken.html' 'U-10 placeholders /broken.html'; do
  status=$(jq -r --arg t "$title" '.results[] | select(.title == $t) | .status' "$result")
  [[ "$status" = fail ]] || fail "broken: '$title' is '${status:-missing}', want fail"
done
# Each defect planted in broken.html must be named in the problems.
for want in 'image-alt' 'color-contrast' 'horizontal scroll' 'fixture: something broke' \
  'HTTP 404 GET http://127.0.0.1:8765/missing.json' 'broken image' 'placeholder image name' \
  '(stretched)' 'placeholder text /lorem ipsum/' 'placeholder text /coming soon/'; do
  jq -e --arg w "$want" '[.results[].problems[] | select(contains($w))] | length > 0' "$result" > /dev/null ||
    fail "broken: no problem mentions '$want'"
done

rc=$(run ignore)
result="$out/ignore/web-result.json"
[[ "$rc" -eq 0 ]] || fail "ignore: kit exited $rc, want 0"
ignored=$(jq '[.results[].ignored[]] | length' "$result")
[[ "$ignored" -ge 3 ]] || fail "ignore: want the accepted items under ignored, got $ignored"

if [[ "$failures" -gt 0 ]]; then
  echo "$failures fixture check(s) failed; reports in $out"
  exit 1
fi
echo "All fixture checks passed; reports in $out"
