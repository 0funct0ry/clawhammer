import { test, expect, storageState } from "./fixtures";
import { ORG, REPO } from "./seed-data";

// Performance (SPEC §20.4 profile: 1 vCPU, so 4x CPU throttling): Largest Contentful Paint on the Repository page under 1.5 s,
// fonts preloaded, and CodeMirror absent from the initial load (it only loads on editing surfaces).
test("repository page: LCP < 1.5 s, fonts preloaded, no CodeMirror on load", async ({ browser }) => {
  const ctx = await browser.newContext({ storageState });
  const page = await ctx.newPage();
  const cdp = await ctx.newCDPSession(page);
  await cdp.send("Emulation.setCPUThrottlingRate", { rate: 4 });
  const loaded: string[] = [];
  page.on("response", (r) => { if (/\.js(\?|$)/.test(r.url())) loaded.push(r.url()); });
  await page.addInitScript(() => {
    (window as any).__lcp = 0;
    new PerformanceObserver((l) => { for (const e of l.getEntries()) (window as any).__lcp = e.startTime; }).observe({ type: "largest-contentful-paint", buffered: true });
  });
  await page.goto(`/${ORG}/${REPO}`);
  await page.waitForLoadState("networkidle");
  const lcp = await page.evaluate(() => (window as any).__lcp as number);
  expect(lcp).toBeGreaterThan(0);
  expect(lcp).toBeLessThan(1500);
  expect(await page.locator('link[rel="preload"][as="font"]').count()).toBeGreaterThan(0);
  expect(loaded.filter((u) => /CodeEditor/i.test(u))).toEqual([]);
  await ctx.close();
});
