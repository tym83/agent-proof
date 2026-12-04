# Site check

The site check opens every route of a website in Chromium and fails when a page breaks one of the web rules of [principle 3](../../principles/03-ux.md). It works for any site that a browser can load: a Vite or TypeScript app served by `vite preview`, a Hugo site served by `hugo server`, or a preview deployment. The check only reads pages; it never submits forms.

## What it checks

Each check is a separate Playwright test whose title starts with the rule ID, so a failure names the rule and the history of a test can be compared between runs.

| Test title | Rule | Fails when |
|---|---|---|
| `U-08 axe <route> [<theme>]` | U-08 | axe reports a violation with the WCAG 2.2 A and AA tags, in each theme, at the desktop width |
| `U-09 overflow <route> [<viewport>]` | U-09 | the page scrolls sideways (`scrollWidth > innerWidth`) at 390, 360 or 1280 px; a full-page screenshot is attached at every width |
| `U-09 console <route>` | U-09 | the page logs a console error or an uncaught exception, or a request to the site's own origin fails or returns 4xx or 5xx |
| `U-10 placeholders <route>` | U-10 | an image is broken, comes from a placeholder service or has `placeholder` or `lorem` in its address, an image is stretched by more than 5%, or the text contains "lorem ipsum" or "coming soon" |
| `U-12 visual <route> [<viewport> <theme>]` | U-12 | the page differs from its screenshot baseline (only with `checks.visual: true`) |
| `V-01 overlap`, `V-02 clipped`, `V-04 overflow`, `V-05 wraps <route> [sweep-320-1440]` | V-01, V-02, V-04, V-05 | at any width of the sweep, text overlaps text or a control, text is cut off or truncated without its full text, the page scrolls sideways, or a button or short label wraps |
| `V-03 covered`, `V-06 shift`, `V-07 images <route> [<viewport>]` | V-03, V-06, V-07 | at the narrowest and widest viewport, something covers a control or an in-page link target, the layout shift reaches 0.1, or an image is stretched |
| `V-08` to `V-20 <check> <route> [<viewport>]`, `V-13 orphans`, `V-21 style` | V-08 to V-21 | never fail; they record signals when the page breaks a design convention of [principle 9](../../principles/09-visual-design.md) |

The check scrolls through each page before it looks at images, so lazy images load first. An image whose proportions differ from its box fails only when it is stretched, which is the default `object-fit: fill`. With `cover` or `contain` the picture keeps its proportions, and the check records a note instead.

The visual design checks of [principle 9](../../principles/09-visual-design.md) come in two kinds. Layout defects (V-01 to V-07) fail like the U-xx checks. V-01, V-02, V-04 and V-05 run at every width of a sweep (`checks.sweep`, 320 to 1440 px in steps of 40), and each problem names the widths at which it occurs. A full-page screenshot is attached at the first failing width. Conventions (V-08 to V-21) measure spacing, gaps, edges, type, measure, headings, structure, colours, the accent, icons, dominance, proportions and the reading path at the narrowest and widest viewport. They never fail: what they find goes to `signals` in `web-result.json`, with a screenshot of the first screen. Overlap and wrapping are counted from the line boxes of text nodes, so a wrapped link or an icon beside a label does not count as a problem.

Screenshot baselines (U-12) are written only inside the official Playwright container, where fonts and rendering match CI. Outside it the check compares against existing baselines and refuses to write new ones.

## Configuration

The site and its routes are described in `agent-proof-web.yaml`:

```yaml
apiVersion: agent-proof.dev/v1
kind: WebCheck
baseURL: https://damn.academy        # $AGENT_PROOF_BASE_URL overrides it
routes:
  - path: /
    name: home                         # optional; used in file names
  - /#/courses                         # hash routes of a single-page app work too
  - /learn/devops-basics/
themes:                                # default: light and dark by prefers-color-scheme
  - name: dark
    colorScheme: dark
    localStorage: {dt.theme: dark}     # set before the page's scripts run
viewports:                             # default: 390x844, 360x780 and 1280x800
  - {name: phone-390, width: 390, height: 844}
  - {name: phone-360, width: 360, height: 780}
  - {name: desktop-1280, width: 1280, height: 800}
checks:
  axe: true
  layout: true
  console: true
  placeholders: true
  visual: false
  layoutDefects: true                  # V-01 to V-07
  conventions: true                    # V-08 to V-21, signals only
  sweep: {from: 320, to: 1440, step: 40}
style:                                 # the style spec of principle 9; every key optional
  spacing: {scale: [0, 4, 8, 12, 16, 24, 32, 48, 64]}
  type: {scale: [14, 16, 20, 24, 32, 48], maxSizes: 8, maxWeights: 3, maxFamilies: 2}
  measure: {min: 45, max: 75, hardMax: 90}
  colors: ["#1a1a1a", "#ffffff", "#0b57d0"]   # and/or tokens: design/tokens.json (W3C design tokens)
  accent: "#0b57d0"
  proportions: ["16:9", "3:2", "1:1"]
  deviations:
    - selector: .hero h1
      rule: V-10
      reason: The headline hangs into the left margin on purpose.
settleMs: 300                          # wait after the network is quiet
baselineDir: agent-proof-web-baselines # U-12 baselines, relative to this file
ignore:
  - rule: U-09
    route: /                           # optional; without it the entry applies to every route
    match: "api.example.com/metrics"   # a substring of the problem text
    reason: The analytics endpoint is blocked in CI on purpose.
```

An ignore entry needs a reason of at least ten characters, and it can name a defect rule V-01 to V-07 as well as U-08 to U-12. A style deviation silences one convention for the elements inside its selector; the covered items are listed under `declared` with the reason, and a deviation that matches nothing on any route is reported. A deviation against a defect rule is refused, because a defect is wrong in every style. Ignored items do not fail the test, and they are listed with their reason under `ignored` in `web-result.json`, so a reviewer sees each one. [examples/damn-academy.yaml](examples/damn-academy.yaml) is the configuration of the pilot site.

## Running it

In CI, call the reusable workflow:

```yaml
permissions: {}
jobs:
  site:
    permissions: {contents: read}
    uses: tym83/agent-proof/.github/workflows/ts-site.yml@<sha> # v0.2.0
    with:
      config: agent-proof-web.yaml
      serve-command: npm ci && npm run build && npx vite preview --port 4173 --strictPort
      base-url: http://127.0.0.1:4173
```

For a Hugo site the serve command is `hugo server --port 1313 --bind 127.0.0.1`. Without `serve-command`, the check runs against `base-url` or the `baseURL` of the configuration. The workflow runs in the Playwright container pinned by digest, adds an annotation for every failed test and a job summary, and uploads the reports as the `agent-proof-web` artifact.

On a Linux machine or a pod with Node 24:

```bash
cd runners/web
npm ci
npx playwright install --with-deps chromium
AGENT_PROOF_WEB_CONFIG=/path/to/agent-proof-web.yaml AGENT_PROOF_WEB_OUT=/tmp/site npx playwright test
```

The tests run in one worker, which keeps timings and screenshots stable on small CI runners. On a bigger machine set `AGENT_PROOF_WEB_WORKERS` to run more at once. The command exits 0 when every test passed and 1 otherwise.

## Output

`AGENT_PROOF_WEB_OUT` (default `./agent-proof-web`) receives:

- `html/`, the Playwright HTML report with screenshots and traces of failed tests;
- `junit.xml`, for CI systems that read JUnit;
- `web-result.json`, one entry per test with the rule, route, viewport, theme, status, problems, ignored items, signals, declared items, notes and evidence paths, plus the declared deviations with the number of elements each matched, valid against [schemas/web-result.v1.json](../../schemas/web-result.v1.json);
- `test-results/`, the screenshots and the `problems.json` of each test.

`agent-proof persona check --web-result` reads `web-result.json`: a persona finding whose evidence names a failed test there counts as confirmed (U-16).

## Screenshots for the art director

`src/capture.mjs` takes the first screen and the full page of a URL, or of every product in `runners/art-director/references.yaml`, at 360 and 1280 px, for the art-director judgement in [runners/art-director](../art-director/README.md):

```bash
node src/capture.mjs --out shots --url https://example.com/ --name example-home
node src/capture.mjs --out refs --references ../art-director/references.yaml
```

## Testing the kit

`test/fixtures-test.sh` serves the pages in `fixtures/site/` and runs the kit on nine configurations. On `broken.html` every U-xx check must fail and name each planted defect: the overflow, the contrast and the missing alt text, the console error and the 404, the broken, placeholder and stretched images, and the placeholder text. On `clean.html` every check must pass, and with `ignore.yaml` the accepted items must move to `ignored`. On `visual-defects.html` every V-01 to V-07 test must fail and name its defect, and `visual-ignore.yaml` must accept one of them. On `visual-conventions.html` every convention must record a signal while no test fails; `visual-declared.yaml` must move the declared items to `declared` and report a stale deviation. `visual-clean.html` must pass with no signal at all, and `visual-refused.yaml`, which declares a deviation against a defect, must be refused. The CI of agent-proof runs this script in the Playwright container.
