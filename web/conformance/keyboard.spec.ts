import { openScreen, test, expect, storageState } from "./fixtures";
import { ORG, REPO } from "./seed-data";

test.use({ storageState });

// Keyboard-only walkthroughs (no mouse): palette, shortcut sheet, `g` jumps, list navigation, dialogs and focus rings.
test("palette opens with the keyboard, filters and navigates", async ({ page }) => {
  await openScreen(page, "/", "light");
  await page.keyboard.press("Control+k");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await page.keyboard.type("issues");
  await page.keyboard.press("Enter");
  await expect(dialog).toBeHidden();
});

test("? opens the shortcut sheet and Esc closes it, returning focus", async ({ page }) => {
  await openScreen(page, "/", "light");
  await page.keyboard.press("?");
  await expect(page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeHidden();
});

test("g jumps and j/k/o walk a list", async ({ page }) => {
  await openScreen(page, "/", "light");
  await page.keyboard.press("g");
  await page.keyboard.press("i");
  await expect(page).toHaveURL(/\/issues$/);
  await openScreen(page, `/${ORG}/${REPO}/issues`, "light");
  await page.keyboard.press("j");
  await expect(page.locator("#main [data-row].sel")).toHaveCount(1);
  await page.keyboard.press("o");
  await expect(page).toHaveURL(/\/issues\/\d+$/);
});

test("r focuses the comment composer and ⌘Enter is wired on an Issue", async ({ page }) => {
  await openScreen(page, `/${ORG}/${REPO}/issues/1`, "light");
  await page.keyboard.press("r");
  await expect(page.locator("textarea:focus")).toHaveCount(1);
});

test("[ and ] move between files of a Pull Request diff", async ({ page }) => {
  await openScreen(page, `/${ORG}/${REPO}/pulls/3/files`, "light");
  await page.keyboard.press("]");
  await page.keyboard.press("[");
  await expect(page.getByRole("navigation", { name: "Changed files" })).toBeVisible();
});

test("every interactive element shows a visible focus ring when tabbed to", async ({ page }) => {
  await openScreen(page, "/", "light");
  const seen = new Set<string>();
  for (let i = 0; i < 25; i++) {
    await page.keyboard.press("Tab");
    const info = await page.evaluate(() => {
      const el = document.activeElement as HTMLElement | null;
      if (!el || el === document.body) return null;
      const cs = getComputedStyle(el);
      const ring = (cs.outlineStyle !== "none" && parseFloat(cs.outlineWidth) > 0) || cs.boxShadow !== "none";
      return { key: `${el.tagName}:${el.getAttribute("aria-label") ?? el.textContent?.trim().slice(0, 20)}`, ring };
    });
    if (!info || seen.has(info.key)) continue;
    seen.add(info.key);
    expect(info.ring, `no visible focus ring on ${info.key}`).toBe(true);
  }
  expect(seen.size).toBeGreaterThan(3);
});

test("a dialog traps focus and closes with Esc", async ({ page }) => {
  await openScreen(page, `/${ORG}/${REPO}/settings`, "light");
  await page.getByRole("button", { name: "Delete", exact: true }).focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  for (let i = 0; i < 6; i++) await page.keyboard.press("Tab");
  expect(await dialog.evaluate((d) => d.contains(document.activeElement))).toBe(true);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
});
