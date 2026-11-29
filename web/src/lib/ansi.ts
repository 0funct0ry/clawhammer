/** One run of text with the SGR state active for it. */
export interface AnsiSegment { text: string; fg?: string; bg?: string; bold?: boolean; dim?: boolean; italic?: boolean; underline?: boolean }

const BASIC = ["#000000", "#cd3131", "#0dbc79", "#e5e510", "#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5"];
const BRIGHT = ["#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#ffffff"];

function color256(n: number): string | undefined {
  if (n < 0 || n > 255) return undefined;
  if (n < 8) return BASIC[n];
  if (n < 16) return BRIGHT[n - 8];
  if (n >= 232) { const v = 8 + (n - 232) * 10; return `rgb(${v},${v},${v})`; }
  const i = n - 16, lv = (x: number) => (x === 0 ? 0 : 55 + x * 40);
  return `rgb(${lv(Math.floor(i / 36))},${lv(Math.floor((i % 36) / 6))},${lv(i % 6)})`;
}

// CSI sequences (`ESC [ … final`), OSC (`ESC ] … BEL|ST`) and lone two-byte escapes.
// eslint-disable-next-line no-control-regex
const ESC = /\x1b(?:\[([0-9;:?]*)([ -/]*)([@-~])|\][^\x07\x1b]*(?:\x07|\x1b\\)|[@-Z\\-_])/g;

/**
 * Parses ANSI SGR (16/256/truecolor, bold, dim, italic, underline) into styled segments.
 * Every other escape sequence is dropped. The result is meant for React text nodes, never innerHTML.
 */
export function parseAnsi(input: string): AnsiSegment[] {
  const out: AnsiSegment[] = [];
  let st: Omit<AnsiSegment, "text"> = {};
  let last = 0;
  const push = (t: string) => { if (t) out.push({ text: t, ...st }); };
  for (const m of input.matchAll(ESC)) {
    push(input.slice(last, m.index));
    last = m.index! + m[0].length;
    if (m[3] !== "m") continue;
    const p = (m[1] || "0").split(/[;:]/).map((x) => (x === "" ? 0 : Number(x)));
    for (let i = 0; i < p.length; i++) {
      const c = p[i];
      if (c === 0) st = {};
      else if (c === 1) st = { ...st, bold: true };
      else if (c === 2) st = { ...st, dim: true };
      else if (c === 3) st = { ...st, italic: true };
      else if (c === 4) st = { ...st, underline: true };
      else if (c === 22) st = { ...st, bold: false, dim: false };
      else if (c === 23) st = { ...st, italic: false };
      else if (c === 24) st = { ...st, underline: false };
      else if (c >= 30 && c <= 37) st = { ...st, fg: BASIC[c - 30] };
      else if (c >= 90 && c <= 97) st = { ...st, fg: BRIGHT[c - 90] };
      else if (c >= 40 && c <= 47) st = { ...st, bg: BASIC[c - 40] };
      else if (c >= 100 && c <= 107) st = { ...st, bg: BRIGHT[c - 100] };
      else if (c === 39) st = { ...st, fg: undefined };
      else if (c === 49) st = { ...st, bg: undefined };
      else if (c === 38 || c === 48) {
        const key = c === 38 ? "fg" : "bg";
        if (p[i + 1] === 5) { st = { ...st, [key]: color256(p[i + 2]) }; i += 2; }
        else if (p[i + 1] === 2) { st = { ...st, [key]: `rgb(${p[i + 2] & 255},${p[i + 3] & 255},${p[i + 4] & 255})` }; i += 4; }
      }
    }
  }
  push(input.slice(last));
  return out;
}

/** The text without any escape sequences. */
export function stripAnsi(s: string): string {
  return s.replace(ESC, "");
}
