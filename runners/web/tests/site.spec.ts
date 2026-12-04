// One test per rule, route, theme and viewport. Titles start with the rule ID
// and stay stable, so JUnit history and web-result.json can be compared
// between runs. The metadata of each test is in its "agent-proof" annotation.
import { expect, test } from '@playwright/test';
import { add, axe, inPlaywrightImage, message, newOutcome, open, overflow, placeholders, record, watch } from '../src/checks';
import { loadConfig, type Rule, type Theme, type Viewport } from '../src/config';

const cfg = loadConfig();
const light = cfg.themes.find((t) => t.colorScheme === 'light') ?? cfg.themes[0];

function meta(rule: Rule, check: string, route: string, viewport: Viewport, theme: Theme) {
  return {
    annotation: {
      type: 'agent-proof',
      description: JSON.stringify({ rule, check, route, viewport, theme: theme.name }),
    },
  };
}

for (const route of cfg.routes) {
  test.describe(route.path, () => {
    if (cfg.checks.axe) {
      for (const theme of cfg.themes) {
        test.describe(() => {
          test.use({ colorScheme: theme.colorScheme, viewport: cfg.desktop });
          test(`U-08 axe ${route.path} [${theme.name}]`, meta('U-08', 'axe', route.path, cfg.desktop, theme), async ({ page }, testInfo) => {
            await open(page, cfg, route.path, theme);
            const { outcome, raw } = await axe(page, cfg, route.path);
            await record(testInfo, outcome, { violations: raw });
            expect(outcome.problems, message('U-08', 'axe violation(s) with WCAG 2.2 AA tags', outcome)).toEqual([]);
          });
        });
      }
    }

    if (cfg.checks.layout) {
      for (const viewport of cfg.viewports) {
        test.describe(() => {
          test.use({ colorScheme: light.colorScheme, viewport });
          test(`U-09 overflow ${route.path} [${viewport.name}]`, meta('U-09', 'overflow', route.path, viewport, light), async ({ page }, testInfo) => {
            await open(page, cfg, route.path, light);
            const outcome = await overflow(page, cfg, route.path);
            // Screenshots for review at every width, pass or fail (U-09).
            const shot = testInfo.outputPath(`${route.name}-${viewport.name}.png`);
            await page.screenshot({ path: shot, fullPage: true });
            await testInfo.attach(`screenshot ${viewport.name}`, { path: shot, contentType: 'image/png' });
            await record(testInfo, outcome);
            expect(outcome.problems, message('U-09', 'layout problem(s)', outcome)).toEqual([]);
          });
        });
      }
    }

    if (cfg.checks.console) {
      test.describe(() => {
        test.use({ colorScheme: light.colorScheme, viewport: cfg.desktop });
        test(`U-09 console ${route.path}`, meta('U-09', 'console', route.path, cfg.desktop, light), async ({ page }, testInfo) => {
          const seen = watch(page, cfg);
          await open(page, cfg, route.path, light);
          const outcome = newOutcome();
          for (const item of seen()) add(outcome, cfg, 'U-09', route.path, item);
          await record(testInfo, outcome);
          expect(outcome.problems, message('U-09', 'console error(s) or failed request(s)', outcome)).toEqual([]);
        });
      });
    }

    if (cfg.checks.placeholders) {
      test.describe(() => {
        test.use({ colorScheme: light.colorScheme, viewport: cfg.desktop });
        test(`U-10 placeholders ${route.path}`, meta('U-10', 'placeholders', route.path, cfg.desktop, light), async ({ page }, testInfo) => {
          await open(page, cfg, route.path, light);
          const { outcome, notes } = await placeholders(page, cfg, route.path);
          await record(testInfo, outcome, { notes });
          expect(outcome.problems, message('U-10', 'unfinished item(s)', outcome)).toEqual([]);
        });
      });
    }

    if (cfg.checks.visual) {
      for (const viewport of cfg.viewports) {
        for (const theme of cfg.themes) {
          test.describe(() => {
            test.use({ colorScheme: theme.colorScheme, viewport });
            test(`U-12 visual ${route.path} [${viewport.name} ${theme.name}]`, meta('U-12', 'visual', route.path, viewport, theme), async ({ page }, testInfo) => {
              if (testInfo.config.updateSnapshots !== 'none' && !inPlaywrightImage()) {
                throw new Error(
                  'U-12: screenshot baselines are written only inside the official Playwright container ' +
                    '(mcr.microsoft.com/playwright), where fonts and rendering match CI. Run with --update-snapshots=none here, ' +
                    'or regenerate the baselines in the container.',
                );
              }
              await open(page, cfg, route.path, theme);
              await expect(page).toHaveScreenshot(`${route.name}-${viewport.name}-${theme.name}.png`, {
                fullPage: true,
                animations: 'disabled',
                mask: [page.locator('[data-volatile]')],
                maxDiffPixelRatio: 0.002,
              });
            });
          });
        }
      }
    }
  });
}
