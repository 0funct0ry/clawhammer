import { defineConfig } from "@playwright/test";

declare const process: { env: Record<string, string | undefined> };

// Specs share ONE server and data dir and build on each other, so they run in file-name order: keep the numeric prefix
// (010_, 020_, …) of a new spec above the specs it depends on and below those that depend on it.
// E2E runs against the built binary on a FRESH data dir (setup is part of the suite):
// `make build`, then `pnpm e2e`. Set CWH_URL to target an already running fresh instance instead.
export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  // The default 30 s is too tight for the long multi-step journeys on a shared CI runner (140 timed out there, passed locally).
  timeout: process.env.CI ? 90_000 : 60_000,
  // A step that stalls fails after 15 s with its own line number and a trace, not as a blanket test timeout.
  expect: { timeout: 15_000 },
  use: {
    baseURL: process.env.CWH_URL ?? "http://127.0.0.1:7420",
    actionTimeout: 15_000,
    navigationTimeout: 20_000,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  webServer: process.env.CWH_URL ? undefined : {
    command: "rm -rf .e2e-data && ../bin/clawhammer server -l 127.0.0.1:7420 -d .e2e-data",
    url: "http://127.0.0.1:7420/healthz",
    reuseExistingServer: false,
  },
});
