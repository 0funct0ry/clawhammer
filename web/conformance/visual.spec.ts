import { openScreen, test, expect, storageState } from "./fixtures";
import { SCREENS, THEMES, WIDTHS } from "./routes";

// Visual regression: every screen of MOCKUP.html's "All screens" list in light and dark at 375, 768 and 1440 px.
for (const s of SCREENS) {
  for (const theme of THEMES) {
    for (const w of WIDTHS) {
      test(`${s.name} · ${theme} · ${w.name}`, async ({ browser }) => {
        const ctx = await browser.newContext({ viewport: { width: w.width, height: w.height }, storageState: s.anon ? undefined : storageState });
        const page = await ctx.newPage();
        await openScreen(page, s.path, theme);
        await expect(page).toHaveScreenshot(`${s.name}-${theme}-${w.name}.png`);
        await ctx.close();
      });
    }
  }
}
