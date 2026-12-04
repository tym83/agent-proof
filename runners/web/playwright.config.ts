// Playwright configuration of the agent-proof site check. The site and the
// routes come from agent-proof-web.yaml ($AGENT_PROOF_WEB_CONFIG); reports go
// to $AGENT_PROOF_WEB_OUT (default ./agent-proof-web):
//   html/            Playwright HTML report
//   junit.xml        JUnit XML
//   web-result.json  machine-readable result (schemas/web-result.v1.json)
//   test-results/    screenshots, traces and problems.json per test
import { defineConfig } from '@playwright/test';
import * as path from 'node:path';
import { inPlaywrightImage } from './src/checks';
import { loadConfig, outDir } from './src/config';

const cfg = loadConfig();
const out = outDir();

export default defineConfig({
  testDir: './tests',
  outputDir: path.join(out, 'test-results'),
  fullyParallel: true,
  forbidOnly: true,
  retries: 0,
  // One worker keeps screenshots and timings stable on small CI runners;
  // AGENT_PROOF_WEB_WORKERS raises it on a bigger machine.
  workers: Number(process.env.AGENT_PROOF_WEB_WORKERS ?? '1'),
  timeout: 90_000,
  reporter: [
    ['list'],
    ['html', { outputFolder: path.join(out, 'html'), open: 'never' }],
    ['junit', { outputFile: path.join(out, 'junit.xml') }],
    ['./src/reporter.ts', { outputFile: path.join(out, 'web-result.json'), configFile: cfg.file, baseURL: cfg.baseURL, deviations: cfg.style.deviations }],
  ],
  // Baselines are written only in the Playwright container (U-12).
  updateSnapshots: inPlaywrightImage() ? 'missing' : 'none',
  snapshotPathTemplate: path.join(cfg.baselineDir, '{arg}{ext}'),
  use: {
    baseURL: cfg.baseURL,
    trace: 'retain-on-failure',
    browserName: 'chromium',
  },
});
