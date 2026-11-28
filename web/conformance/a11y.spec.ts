import AxeBuilder from "@axe-core/playwright";
import { openScreen, test, expect, storageState } from "./fixtures";
import { SCREENS, THEMES } from "./routes";

// Accessibility: axe (WCAG 2.2 A/AA) on every route in both themes; zero serious or critical violations.
for (const s of SCREENS) {
  for (const theme of THEMES) {
    test(`axe: ${s.name} · ${theme}`, async ({ browser }) => {
      const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, storageState: s.anon ? undefined : storageState });
      const page = await ctx.newPage();
      await openScreen(page, s.path, theme);
      const res = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze();
      const bad = res.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
      const detail = (n: (typeof bad)[number]["nodes"][number]) => {
        const d: any = n.any[0]?.data;
        return `${n.target.join(" ")}${d?.fgColor ? ` [${d.fgColor} on ${d.bgColor} = ${d.contrastRatio}]` : ""}`;
      };
      expect(bad.map((v) => `${v.id}: ${v.nodes.slice(0, 4).map(detail).join(" | ")}`)).toEqual([]);
      await ctx.close();
    });
  }
}
