import { readFileSync } from "node:fs";
import { check, PAIRS, parseThemes, ratio } from "../../scripts/contrast";

// vitest runs from web/, where the token file lives.
const css = readFileSync("src/styles/tokens.css", "utf8");

it("every token pair meets WCAG 2.2 AA in light, dark and system-dark", () => {
  const { checked, failures } = check(css);
  expect(failures).toEqual([]);
  expect(checked).toBe(PAIRS.length * 3);
});

it("parses the three theme blocks with the same token names", () => {
  const t = parseThemes(css);
  expect(Object.keys(t.light).sort()).toEqual(Object.keys(t.dark).sort());
  expect(Object.keys(t["system-dark"]).length).toBeGreaterThan(20);
});

it("computes the WCAG ratio", () => {
  expect(ratio("#000000", "#FFFFFF")).toBeCloseTo(21, 0);
  expect(ratio("#777777", "#777777")).toBeCloseTo(1, 5);
});
