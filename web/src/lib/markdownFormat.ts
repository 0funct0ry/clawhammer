/** Pure text edits behind the Markdown editor toolbar. Each takes the text and the selection and returns the new text and selection. */
export interface Edit { text: string; start: number; end: number }

/** Wrap the selection with `before`/`after` (e.g. **bold**). With an empty selection inserts `placeholder` selected inside the marks. */
export function wrap(text: string, start: number, end: number, before: string, after = before, placeholder = "text"): Edit {
  const sel = text.slice(start, end) || placeholder;
  const out = text.slice(0, start) + before + sel + after + text.slice(end);
  return { text: out, start: start + before.length, end: start + before.length + sel.length };
}

/** Prefix every line touched by the selection (`prefix` may be a function of the line index, for numbered lists). */
export function prefixLines(text: string, start: number, end: number, prefix: string | ((i: number) => string)): Edit {
  const ls = text.lastIndexOf("\n", start - 1) + 1;
  const nl = text.indexOf("\n", end);
  const le = nl === -1 ? text.length : nl;
  const lines = text.slice(ls, le).split("\n").map((l, i) => (typeof prefix === "function" ? prefix(i) : prefix) + l);
  const block = lines.join("\n");
  return { text: text.slice(0, ls) + block + text.slice(le), start: ls, end: ls + block.length };
}

/** Insert `s` at the selection start (replacing the selection) and place the caret after it. */
export function insert(text: string, start: number, end: number, s: string): Edit {
  return { text: text.slice(0, start) + s + text.slice(end), start: start + s.length, end: start + s.length };
}

/** Insert a fenced ```suggestion block. Uses the selected text as its body when there is one (the lines being replaced). */
export function suggestion(text: string, start: number, end: number): Edit {
  const body = text.slice(start, end);
  const block = "```suggestion\n" + body + "\n```";
  const pre = start > 0 && text[start - 1] !== "\n" ? "\n" : "";
  const out = text.slice(0, start) + pre + block + text.slice(end);
  const bs = start + pre.length + "```suggestion\n".length;
  return { text: out, start: bs, end: bs + body.length };
}

/** Insert a link: selection becomes the label and `url` is selected for typing; with no selection a placeholder label is used. */
export function link(text: string, start: number, end: number): Edit {
  const label = text.slice(start, end) || "text";
  const out = text.slice(0, start) + `[${label}](url)` + text.slice(end);
  const us = start + label.length + 3;
  return { text: out, start: us, end: us + 3 };
}
