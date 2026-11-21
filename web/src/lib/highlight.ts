/** Tiny token highlighter for mock code views (Go, YAML, TOML). Real highlighting (chroma) arrives in M5. */
export type Lang = "go" | "yaml" | "toml" | "text";
export interface Tok { text: string; cls?: string }

const rules: Record<Lang, [RegExp, string][]> = {
  go: [[/\/\/.*$/y, "c"], [/"[^"\n]*"/y, "s"], [/\b(?:package|import|func|return|for|if|else|var|const|type|struct|range|nil|err)\b/y, "k"], [/\b\d+\b/y, "n"]],
  yaml: [[/(?<=^\s*)#.*$/y, "c"], [/(?<=^\s*-?\s*)[a-z_]+(?=:)/y, "k"], [/\$\{[^}]*\}/y, "f"]],
  toml: [[/(?<=^\s*)#.*$/y, "c"], [/(?<=^)\[\[?[^\]]+\]\]?$/y, "k"], [/(?<=^)[a-z_]+(?= =)/y, "f"], [/\$\{[^}]*\}/y, "n"]],
  text: [],
};

/** Split one line into styled tokens; classes match the mockup (.k .s .c .f .n). */
export function highlightLine(line: string, lang: Lang): Tok[] {
  const out: Tok[] = [];
  let plain = "";
  for (let i = 0; i < line.length; ) {
    let hit: Tok | null = null;
    for (const [re, cls] of rules[lang]) {
      re.lastIndex = i;
      const m = re.exec(line);
      if (m && m[0].length) { hit = { text: m[0], cls }; break; }
    }
    if (hit) {
      if (plain) { out.push({ text: plain }); plain = ""; }
      out.push(hit);
      i += hit.text.length;
    } else {
      plain += line[i++];
    }
  }
  if (plain) out.push({ text: plain });
  return out;
}
