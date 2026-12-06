import { defineConfig, devices } from "@playwright/test";

// M10.7 conformance suites (visual regression, axe, keyboard, performance). They run against the built
// binary on their OWN fresh data dir and port, seeded with the mockup dataset (northwind / atlas-api) by
// conformance/global-setup.ts, so they do not depend on the order of the older e2e specs.
// `make build`, then `pnpm conformance` (or `pnpm conformance:update` to rewrite the baselines).
const PORT = process.env.CWH_CONFORMANCE_PORT ?? "7421";
export default defineConfig({
  testDir: "./conformance",
  testMatch: /.*\.spec\.ts/,
  workers: 1,
  timeout: 60_000,
  globalSetup: "./conformance/global-setup.ts",
  // Baselines are per browser and platform; regenerate them on the platform CI uses (see docs/reference/design-system.md).
  snapshotPathTemplate: "{testDir}/__screenshots__/{testFilePath}/{arg}{ext}",
  // stylePath hides values that change on every commit or second (version, uptime: `data-volatile`).
  expect: { toHaveScreenshot: { maxDiffPixelRatio: 0.02, animations: "disabled", stylePath: "./conformance/screenshot.css" } },
  use: { baseURL: `http://127.0.0.1:${PORT}`, ...devices["Desktop Chrome"], reducedMotion: "reduce", launchOptions: { executablePath: process.env.CWH_CHROMIUM || undefined } },
  webServer: {
    // No embedded Runner: its container-runtime probe finishes at a random moment and toggles the "Runs cannot start" banner.
    command: `rm -rf .conformance-data && CLAWHAMMER_RUNNER__EMBEDDED__ENABLED=false ../bin/clawhammer server -l 127.0.0.1:${PORT} --ssh-listen 127.0.0.1:2${PORT} -d .conformance-data`,
    url: `http://127.0.0.1:${PORT}/healthz`,
    reuseExistingServer: false,
  },
});
