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

The check scrolls through each page before it looks at images, so lazy images load first. An image whose proportions differ from its box fails only when it is stretched, which is the default `object-fit: fill`. With `cover` or `contain` the picture keeps its proportions, and the check records a note instead.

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
checks: {axe: true, layout: true, console: true, placeholders: true, visual: false}
settleMs: 300                          # wait after the network is quiet
baselineDir: agent-proof-web-baselines # U-12 baselines, relative to this file
ignore:
  - rule: U-09
    route: /                           # optional; without it the entry applies to every route
    match: "api.example.com/metrics"   # a substring of the problem text
    reason: The analytics endpoint is blocked in CI on purpose.
```

An ignore entry needs a reason of at least ten characters. Ignored items do not fail the test, and they are listed with their reason under `ignored` in `web-result.json`, so a reviewer sees each one. [examples/damn-academy.yaml](examples/damn-academy.yaml) is the configuration of the pilot site.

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
- `web-result.json`, one entry per test with the rule, route, viewport, theme, status, problems, ignored items, notes and evidence paths, valid against [schemas/web-result.v1.json](../../schemas/web-result.v1.json);
- `test-results/`, the screenshots and the `problems.json` of each test.

`agent-proof persona check --web-result` reads `web-result.json`: a persona finding whose evidence names a failed test there counts as confirmed (U-16).

## Testing the kit

`test/fixtures-test.sh` serves the pages in `fixtures/site/` and runs the kit on three configurations. On `broken.html` every check must fail and name each planted defect: the overflow, the contrast and the missing alt text, the console error and the 404, the broken, placeholder and stretched images, and the placeholder text. On `clean.html` every check must pass, and with `ignore.yaml` the accepted items must move to `ignored`. The CI of agent-proof runs this script in the Playwright container.
