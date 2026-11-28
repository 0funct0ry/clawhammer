// WCAG 2.2 AA contrast check over src/styles/tokens.css (M10.7). Parses the light, dark and prefers-color-scheme
// token blocks, checks every foreground/background pair that the UI renders, and exits non-zero on a failure.
// Text pairs need 4.5:1; non-text pairs (focus ring, control borders) need 3:1 (WCAG 1.4.3, 1.4.11, 2.4.11).
import { readFileSync } from "node:fs";

type Tokens = Record<string, string>;

/** Extracts `--name:#hex` declarations from one CSS block body. */
function declarations(body: string): Tokens {
  const out: Tokens = {};
  for (const m of body.matchAll(/--([a-z0-9-]+)\s*:\s*(#[0-9a-fA-F]{6})\b/g)) out[m[1]!] = m[2]!;
  return out;
}

/** Returns the body of the first block whose selector starts with `selector` (braces balanced). */
function block(css: string, selector: string, from = 0): string {
  const at = css.indexOf(selector, from);
  if (at < 0) throw new Error(`selector not found: ${selector}`);
  let i = css.indexOf("{", at), depth = 0;
  const start = i + 1;
  for (; i < css.length; i++) {
    if (css[i] === "{") depth++;
    if (css[i] === "}" && --depth === 0) return css.slice(start, i);
  }
  throw new Error(`unbalanced block: ${selector}`);
}

export function parseThemes(css: string): Record<"light" | "dark" | "system-dark", Tokens> {
  const light = declarations(block(css, ':root,[data-theme="light"]'));
  const dark = declarations(block(css, '[data-theme="dark"]{'));
  const media = block(css, "@media (prefers-color-scheme:dark)");
  return { light, dark, "system-dark": declarations(media) };
}

const lum = (hex: string) => {
  const c = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * c[0]! + 0.7152 * c[1]! + 0.0722 * c[2]!;
};
export function ratio(a: string, b: string) {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
  return (x! + 0.05) / (y! + 0.05);
}

/** [foreground token, background token, kind]: "text" needs 4.5:1, "ui" needs 3:1. */
export const PAIRS: [string, string, "text" | "ui"][] = [
  ["foreground", "background", "text"], ["card-foreground", "card", "text"], ["popover-foreground", "popover", "text"],
  ["primary-foreground", "primary", "text"], ["success-foreground", "success", "text"], ["destructive-foreground", "destructive", "text"], ["agent-foreground", "agent", "text"], ["primary-foreground", "primary-hover", "text"], ["secondary-foreground", "secondary", "text"], ["accent-foreground", "accent", "text"],
  ["muted-foreground", "background", "text"], ["muted-foreground", "card", "text"], ["muted-foreground", "muted", "text"],
  ["primary", "background", "text"], ["primary", "card", "text"], ["primary", "primary-soft", "text"],
  ["destructive", "card", "text"], ["destructive", "destructive-soft", "text"],
  ["success", "card", "text"], ["success", "success-soft", "text"],
  ["warning", "card", "text"], ["warning", "warning-soft", "text"],
  ["info", "card", "text"], ["info", "info-soft", "text"],
  ["agent", "card", "text"], ["agent", "agent-soft", "text"],
  ["lease", "card", "text"], ["lease", "lease-soft", "text"],
  ["subtle", "background", "text"], ["subtle", "card", "text"], ["subtle", "muted", "text"], ["subtle", "add", "text"], ["subtle", "del", "text"], ["subtle", "code-bg", "text"],
  ["muted-foreground", "add", "text"], ["muted-foreground", "del", "text"],
  ["ring", "background", "ui"], ["ring", "card", "ui"],
  ["input", "card", "ui"],
];

export function check(css: string) {
  const themes = parseThemes(css);
  const failures: string[] = [];
  let n = 0;
  for (const [theme, t] of Object.entries(themes)) {
    for (const [fg, bg, kind] of PAIRS) {
      if (!t[fg] || !t[bg]) { failures.push(`${theme}: token missing for ${fg} / ${bg}`); continue; }
      n++;
      const r = ratio(t[fg], t[bg]);
      const need = kind === "text" ? 4.5 : 3;
      if (r < need) failures.push(`${theme}: ${fg} ${t[fg]} on ${bg} ${t[bg]} = ${r.toFixed(2)}:1 (needs ${need}:1)`);
    }
  }
  // The explicit dark block and the system-preference block must agree.
  for (const k of Object.keys(themes.dark)) if (themes["system-dark"][k] !== undefined && themes["system-dark"][k] !== themes.dark[k]) failures.push(`dark and system-dark differ for --${k}`);
  return { checked: n, failures };
}

if (process.argv[1]?.endsWith("contrast.ts")) {
  const { checked, failures } = check(readFileSync(new URL("../src/styles/tokens.css", import.meta.url), "utf8"));
  console.log(`contrast: ${checked} token pairs checked across light, dark and system-dark`);
  for (const f of failures) console.error(`FAIL ${f}`);
  process.exit(failures.length ? 1 : 0);
}
