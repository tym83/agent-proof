// Visual design checks of principle 9. Titles start with the rule ID, like
// the U-xx tests in site.spec.ts:
//
//   V-01 overlap, V-02 clipped, V-04 overflow, V-05 wraps and V-13 orphans
//     run at every width of the sweep (checks.sweep, 320–1440 px by 40);
//   V-03 covered, V-06 shift and V-07 images run at the narrowest and the
//     widest viewport;
//   V-08 to V-20 run at the narrowest and the widest viewport and never fail;
//   V-21 style checks the style spec once per route.
//
// Defect tests fail on problems; convention tests only record signals.
import { expect, test } from '@playwright/test';
import * as path from 'node:path';
import { message, open } from '../src/checks';
import { CONVENTION_RULES, loadConfig, phoneViewport, type DefectRule, type Theme, type Viewport } from '../src/config';
import {
  cached,
  conventionOutcome,
  conventions,
  covered,
  images,
  layoutShift,
  recordVisual,
  styleCheck,
  sweep,
  SWEEP_CHECKS,
  sweepOutcome,
  sweepWidths,
  type ConventionResult,
  type SweepResult,
  type SweepRule,
} from '../src/visual';
import { recordShifts } from '../src/visual-page';

const cfg = loadConfig();
const light = cfg.themes.find((t) => t.colorScheme === 'light') ?? cfg.themes[0];
const phone = phoneViewport(cfg);
const pair: Viewport[] = phone.name === cfg.desktop.name ? [cfg.desktop] : [phone, cfg.desktop];
const widths = sweepWidths(cfg);
const sweepViewport: Viewport = { name: `sweep-${widths[0]}-${widths[widths.length - 1]}`, width: widths[0], height: 900 };

function meta(rule: string, check: string, route: string, viewport: Viewport, theme: Theme) {
  return { annotation: { type: 'agent-proof', description: JSON.stringify({ rule, check, route, viewport, theme: theme.name }) } };
}

const CONVENTION_CHECKS: Record<string, string> = {
  'V-08': 'spacing',
  'V-09': 'gaps',
  'V-10': 'edges',
  'V-11': 'type',
  'V-12': 'measure',
  'V-13': 'headings',
  'V-14': 'structure',
  'V-15': 'colors',
  'V-16': 'accent',
  'V-17': 'icons',
  'V-18': 'dominance',
  'V-19': 'proportions',
  'V-20': 'reading-path',
};

for (const route of cfg.routes) {
  test.describe(`visual ${route.path}`, () => {
    if (cfg.checks.layoutDefects || cfg.checks.conventions) {
      test.describe(() => {
        let result: SweepResult;
        test.beforeAll(async ({ browser }, testInfo) => {
          const dir = testInfo.project.outputDir;
          result = await cached(dir, `${route.name}-sweep`, () => sweep(browser, cfg, route.path, light, path.join(dir, 'sweep', route.name)));
        });
        for (const [rule, check] of Object.entries(SWEEP_CHECKS) as [SweepRule, string][]) {
          const signalOnly = rule === 'V-13';
          if (signalOnly ? !cfg.checks.conventions : !cfg.checks.layoutDefects) continue;
          test(`${rule} ${check} ${route.path} [${sweepViewport.name}]`, meta(rule, check, route.path, sweepViewport, light), async ({}, testInfo) => {
            const r = result[rule];
            const o = sweepOutcome(cfg, rule, route.path, r);
            if (r.screenshot) await testInfo.attach(`screenshot ${path.basename(r.screenshot, '.png')}`, { path: r.screenshot, contentType: 'image/png' });
            await recordVisual(testInfo, o);
            if (!signalOnly) expect(o.problems, message(rule as DefectRule, `${check} problem(s) across ${widths[0]}–${widths[widths.length - 1]} px`, o)).toEqual([]);
          });
        }
      });
    }

    if (cfg.checks.layoutDefects) {
      for (const viewport of pair) {
        test.describe(() => {
          test.use({ colorScheme: light.colorScheme, viewport });
          test(`V-03 covered ${route.path} [${viewport.name}]`, meta('V-03', 'covered', route.path, viewport, light), async ({ page }, testInfo) => {
            await open(page, cfg, route.path, light);
            const o = await covered(page, cfg, route.path);
            await recordVisual(testInfo, o);
            expect(o.problems, message('V-03', 'covered element(s)', o)).toEqual([]);
          });
          test(`V-06 shift ${route.path} [${viewport.name}]`, meta('V-06', 'shift', route.path, viewport, light), async ({ page }, testInfo) => {
            await page.addInitScript(recordShifts);
            await open(page, cfg, route.path, light);
            const o = await layoutShift(page, cfg, route.path);
            await recordVisual(testInfo, o);
            expect(o.problems, message('V-06', 'layout shift problem(s)', o)).toEqual([]);
          });
        });
        test.describe(() => {
          test.use({ colorScheme: light.colorScheme, viewport, deviceScaleFactor: 2 });
          test(`V-07 images ${route.path} [${viewport.name}]`, meta('V-07', 'images', route.path, viewport, light), async ({ page }, testInfo) => {
            await open(page, cfg, route.path, light);
            const o = await images(page, cfg, route.path);
            await recordVisual(testInfo, o);
            expect(o.problems, message('V-07', 'image problem(s)', o)).toEqual([]);
          });
        });
      }
    }

    if (cfg.checks.conventions) {
      for (const viewport of pair) {
        test.describe(() => {
          let result: ConventionResult;
          let shot = '';
          test.beforeAll(async ({ browser }, testInfo) => {
            const dir = testInfo.project.outputDir;
            shot = path.join(dir, 'conventions', `${route.name}-${viewport.name}.png`);
            result = await cached(dir, `${route.name}-${viewport.name}-conventions`, () => conventions(browser, cfg, route.path, light, viewport, shot));
          });
          for (const rule of CONVENTION_RULES) {
            const check = CONVENTION_CHECKS[rule];
            if (!check) continue;
            test(`${rule} ${check} ${route.path} [${viewport.name}]`, meta(rule, check, route.path, viewport, light), async ({}, testInfo) => {
              const o = conventionOutcome(cfg, rule, result[rule]);
              if (o.signals.length > 0) await testInfo.attach(`screenshot ${viewport.name}`, { path: shot, contentType: 'image/png' });
              await recordVisual(testInfo, o);
            });
          }
        });
      }

      test.describe(() => {
        test.use({ colorScheme: light.colorScheme, viewport: cfg.desktop });
        test(`V-21 style ${route.path}`, meta('V-21', 'style', route.path, cfg.desktop, light), async ({ page }, testInfo) => {
          await open(page, cfg, route.path, light);
          const { outcome, matches } = await styleCheck(page, cfg);
          await recordVisual(testInfo, outcome, { deviationMatches: matches });
        });
      });
    }
  });
}
