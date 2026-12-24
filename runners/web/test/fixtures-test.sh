#!/usr/bin/env bash
# Shows that every check of the site kit can fail: serves the fixture pages
# on 127.0.0.1:8765, runs the kit on each fixture configuration and compares
# web-result.json with what each fixture must produce.
#
#   clean.yaml               every test passes
#   broken.yaml              every test fails: axe in both themes, overflow at
#                            every width, console, placeholders
#   ignore.yaml              passes, and the accepted items are listed under "ignored"
#   visual-defects.yaml      every defect test of principle 9 fails (V-01 to V-07)
#   visual-ignore.yaml       an ignored defect passes; the others still fail
#   visual-conventions.yaml  every convention test records a signal; none fails
#   visual-declared.yaml     declared deviations move items to "declared", and a
#                            deviation that matches nothing is reported
#   visual-clean.yaml        every test passes with no signal at all
#   visual-refused.yaml      a deviation against a defect is refused
#
# It also runs src/capture.mjs on cookie-banner.html: the screenshot for the
# art director must not show the cookie banner.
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
[[ "$total" -eq 45 ]] || fail "clean: want 45 tests, got $total"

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

rc=$(run visual-defects)
result="$out/visual-defects/web-result.json"
[[ "$rc" -eq 1 ]] || fail "visual-defects: kit exited $rc, want 1"
for title in 'V-01 overlap' 'V-02 clipped' 'V-04 overflow' 'V-05 wraps'; do
  status=$(jq -r --arg t "$title /visual-defects.html [sweep-320-1440]" '.results[] | select(.title == $t) | .status' "$result")
  [[ "$status" = fail ]] || fail "visual-defects: '$title' is '${status:-missing}', want fail"
done
for title in 'V-03 covered' 'V-06 shift' 'V-07 images'; do
  for vp in phone-360 desktop-1280; do
    status=$(jq -r --arg t "$title /visual-defects.html [$vp]" '.results[] | select(.title == $t) | .status' "$result")
    [[ "$status" = fail ]] || fail "visual-defects: '$title [$vp]' is '${status:-missing}', want fail"
  done
done
for want in 'overlaps text "From 49 EUR"' 'is cut off by main > div.cell' 'truncated with an ellipsis' \
  'horizontal scroll; widest: main > div.row > div (at 720–880 px)' '"Explore the platform" in main > button.narrow wraps' \
  'is covered by div.cookie' 'target of link "#details"' 'cumulative layout shift' 'stretched by 50%'; do
  jq -e --arg w "$want" '[.results[] | .problems[] | select(contains($w))] | length > 0' "$result" > /dev/null || fail "visual-defects: no problem mentions '$want'"
done

rc=$(run visual-ignore)
result="$out/visual-ignore/web-result.json"
[[ "$rc" -eq 1 ]] || fail "visual-ignore: kit exited $rc, want 1 (the other defects still fail)"
status=$(jq -r '.results[] | select(.rule == "V-05") | .status' "$result")
[[ "$status" = pass ]] || fail "visual-ignore: V-05 is '$status', want pass"
jq -e --arg w 'Explore the platform' '[.results[] | select(.rule == "V-05") | .ignored[].item | select(contains($w))] | length > 0' "$result" > /dev/null || fail "visual-ignore: the wrap is not under ignored"

rc=$(run visual-conventions)
result="$out/visual-conventions/web-result.json"
[[ "$rc" -eq 0 ]] || fail "visual-conventions: kit exited $rc, want 0 (signals never fail)"
for rule in V-08 V-09 V-10 V-11 V-12 V-13 V-14 V-15 V-16 V-17 V-18 V-19 V-20 V-21; do
  n=$(jq --arg r "$rule" '[.results[] | select(.rule == $r) | .signals[]] | length' "$result")
  [[ "$n" -gt 0 ]] || fail "visual-conventions: no signal for $rule"
done
for want in 'near-miss, likely a defect' 'horizontal gaps 16, 26' 'font weights' 'leaves "today" alone' \
  'near-duplicate colours' 'covers' 'outline icons' 'share the largest size' 'media use 4 proportions' \
  'is not in the first screen' 'has no style block'; do
  jq -e --arg w "$want" '[.results[] | .signals[].message | select(contains($w))] | length > 0' "$result" > /dev/null || fail "visual-conventions: no signal mentions '$want'"
done

rc=$(run visual-declared)
result="$out/visual-declared/web-result.json"
[[ "$rc" -eq 0 ]] || fail "visual-declared: kit exited $rc, want 0"
jq -e --arg w 'two pixels on purpose' '[.results[] | select(.rule == "V-10") | .declared[].reason | select(contains($w))] | length > 0' "$result" > /dev/null || fail "visual-declared: the .near edges are not declared"
jq -e --arg w 'p.wide' '[.results[] | select(.rule == "V-12") | .declared[].message | select(contains($w))] | length > 0' "$result" > /dev/null || fail "visual-declared: the wide paragraph is not declared"
jq -e --arg w 'near-miss' '[.results[] | .signals[].message | select(contains($w))] | length > 0' "$result" > /dev/null && fail "visual-declared: a declared near-miss is still a signal"
jq -e --arg w '(p.wide)' '[.results[] | .signals[].message | select(contains($w))] | length > 0' "$result" > /dev/null && fail "visual-declared: a declared measure is still a signal"
jq -e '[.signals[].message | select(contains(".no-such-element"))] | length == 1' "$result" > /dev/null ||
  fail "visual-declared: the stale deviation is not reported"
jq -e '[.deviations[] | select(.selector == ".near" and .matched > 0)] | length == 1' "$result" > /dev/null ||
  fail "visual-declared: the .near deviation lists no matches"

rc=$(run visual-clean)
result="$out/visual-clean/web-result.json"
[[ "$rc" -eq 0 ]] || fail "visual-clean: kit exited $rc, want 0"
summary=$(jq -c .summary "$result")
jq -e '.summary.failed == 0 and .summary.signals == 0' "$result" > /dev/null ||
  fail "visual-clean: want no failure and no signal, got $summary"

rc=$(run visual-refused)
[[ "$rc" -ne 0 ]] || fail "visual-refused: kit exited 0, want a configuration error"
grep -q 'V-01 is a defect and cannot be declared as a deviation' "$out/visual-refused.log" ||
  fail "visual-refused: the log does not explain why the deviation is refused"

# capture.mjs removes a cookie banner before the screenshot. The banner of the
# fixture is solid red at the bottom of the first screen, so a red pixel there
# means the banner was captured.
node "$kit/src/capture.mjs" --out "$out/capture" --url "http://127.0.0.1:$port/cookie-banner.html" --name cookie-banner --widths 1280 > "$out/capture.log" 2>&1 ||
  fail "capture: capture.mjs exited non-zero; see $out/capture.log"
pixel=$(cd "$kit" && node -e '
  const { chromium } = require("@playwright/test");
  (async () => {
    const b = await chromium.launch();
    const p = await b.newPage();
    const png = require("node:fs").readFileSync(process.argv[1]).toString("base64");
    const rgb = await p.evaluate(async (src) => {
      const img = new Image(); img.src = src; await img.decode();
      const c = document.createElement("canvas"); c.width = img.width; c.height = img.height;
      const g = c.getContext("2d"); g.drawImage(img, 0, 0);
      return Array.from(g.getImageData(640, 760, 1, 1).data.slice(0, 3)).join(",");
    }, "data:image/png;base64," + png);
    console.log(rgb); await b.close();
  })();' "$out/capture/cookie-banner-1280.png" 2>> "$out/capture.log") || pixel=missing
[[ "$pixel" == "255,255,255" ]] || fail "capture: the cookie banner is in the screenshot (pixel at 640,760 is $pixel, want 255,255,255)"

if [[ "$failures" -gt 0 ]]; then
  echo "$failures fixture check(s) failed; reports in $out"
  exit 1
fi
echo "All fixture checks passed; reports in $out"
