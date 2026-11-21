import { defineConfig } from "@playwright/test";

declare const process: { env: Record<string, string | undefined> };

// Smoke suite runs against the built binary: `make build && ./bin/clawhammer server -l 127.0.0.1:7420`.
export default defineConfig({
  testDir: "./e2e",
  use: { baseURL: process.env.CWH_URL ?? "http://127.0.0.1:7420" },
  webServer: process.env.CWH_URL ? undefined : { command: "../bin/clawhammer server -l 127.0.0.1:7420", url: "http://127.0.0.1:7420/healthz", reuseExistingServer: true },
});
