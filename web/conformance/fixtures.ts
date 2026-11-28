import { test as base, expect, type Page } from "@playwright/test";
import { FROZEN_NOW } from "./seed-data";

declare const process: { env: Record<string, string | undefined> };

/** Opens `path` with a frozen clock, the given theme and reduced motion, and waits until the screen has settled (no spinners, fonts ready). */
export async function openScreen(page: Page, path: string, theme: "light" | "dark") {
  await page.clock.install({ time: new Date(FROZEN_NOW) });
  await page.emulateMedia({ colorScheme: theme, reducedMotion: "reduce" });
  await page.addInitScript((t) => { try { localStorage.setItem("cwh-theme", t); } catch { /* storage may be blocked */ } }, theme);
  await page.goto(path);
  await page.evaluate(() => document.documentElement.setAttribute("data-theme", matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"));
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Loading…")).toHaveCount(0);
  await page.evaluate(() => (document as any).fonts?.ready);
}

export const test = base.extend({});
export { expect };
export const storageState = "conformance/.auth.json";
export const skipVisualOnCI = process.env.CWH_SKIP_VISUAL === "1";
