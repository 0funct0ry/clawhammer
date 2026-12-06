import { defaultKeymap, history, historyKeymap, indentLess, indentMore } from "@codemirror/commands";
import { json } from "@codemirror/lang-json";
import { yaml } from "@codemirror/lang-yaml";
import { HighlightStyle, StreamLanguage, syntaxHighlighting, indentUnit, type StreamParser } from "@codemirror/language";
import { go } from "@codemirror/legacy-modes/mode/go";
import { shell } from "@codemirror/legacy-modes/mode/shell";
import { toml } from "@codemirror/legacy-modes/mode/toml";
import { Compartment, EditorState, RangeSet, type Extension } from "@codemirror/state";
import { EditorView, GutterMarker, drawSelection, gutter, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers } from "@codemirror/view";
import { tags as t } from "@lezer/highlight";
import { useEffect, useRef } from "react";
import type { CodeLanguage } from "./codeLanguages";

/** CODEOWNERS: `# comments`, a path pattern, then @owners / emails. */
const codeowners: StreamParser<{ start: boolean }> = {
  startState: () => ({ start: true }),
  token(stream, st) {
    if (stream.sol()) st.start = true;
    if (stream.eatSpace()) return null;
    if (stream.peek() === "#") { stream.skipToEnd(); return "comment"; }
    if (stream.match(/^@[\w./-]+/)) return "variableName";
    if (stream.match(/^[\w.+-]+@[\w.-]+/)) return "string";
    if (st.start) { st.start = false; stream.match(/^\S+/); return "keyword"; }
    stream.match(/^\S+/);
    return null;
  },
};

/** Small Markdown highlighter (full @codemirror/lang-markdown drags in the HTML, CSS and JS parsers, ~150 KB). */
const markdownMode: StreamParser<{ fence: boolean }> = {
  startState: () => ({ fence: false }),
  token(stream, st) {
    if (stream.sol() && stream.match(/^\s*```/)) { st.fence = !st.fence; stream.skipToEnd(); return "string"; }
    if (st.fence) { stream.skipToEnd(); return "string"; }
    if (stream.sol() && stream.match(/^#{1,6}\s.*/)) return "heading";
    if (stream.sol() && stream.match(/^\s*>.*/)) return "comment";
    if (stream.sol() && stream.match(/^\s*([-*+]|\d+\.)\s/)) return "keyword";
    if (stream.match(/^`[^`]*`/)) return "string";
    if (stream.match(/^\*\*[^*]+\*\*/)) return "strong";
    if (stream.match(/^\[[^\]]*\]\([^)]*\)/)) return "link";
    if (stream.match(/^[@#][\w./-]+/)) return "variableName";
    stream.next();
    return null;
  },
};

function languageExt(l: CodeLanguage): Extension {
  switch (l) {
    case "go": return StreamLanguage.define(go);
    case "yaml": return yaml();
    case "json": return json();
    case "markdown": return StreamLanguage.define(markdownMode);
    case "toml": return StreamLanguage.define(toml);
    case "shell": return StreamLanguage.define(shell);
    case "codeowners": return StreamLanguage.define(codeowners);
    default: return [];
  }
}

const highlight = HighlightStyle.define([
  { tag: [t.keyword, t.operatorKeyword, t.modifier], color: "var(--code-kw)" },
  { tag: [t.string, t.special(t.string)], color: "var(--code-str)" },
  { tag: [t.number, t.bool, t.null, t.atom], color: "var(--code-num)" },
  { tag: [t.comment, t.lineComment, t.blockComment], color: "var(--code-com)", fontStyle: "italic" },
  { tag: [t.function(t.variableName), t.propertyName, t.definition(t.variableName), t.variableName], color: "var(--code-fn)" },
  { tag: [t.heading, t.strong], fontWeight: "700" },
  { tag: t.link, color: "var(--info)", textDecoration: "underline" },
]);

const theme = EditorView.theme({
  "&": { color: "var(--foreground)", backgroundColor: "var(--code-bg)", height: "100%", fontSize: "12.5px" },
  ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.6" },
  ".cm-content": { caretColor: "var(--primary)" },
  ".cm-gutters": { backgroundColor: "var(--secondary)", color: "var(--subtle)", border: "none", borderRight: "1px solid var(--border)" },
  ".cm-activeLine": { backgroundColor: "color-mix(in srgb, var(--primary) 6%, transparent)" },
  ".cm-activeLineGutter": { backgroundColor: "var(--accent)", color: "var(--foreground)" },
  "&.cm-focused": { outline: "2px solid var(--ring)", outlineOffset: "-2px" },
  ".cm-selectionBackground, &.cm-focused .cm-selectionBackground": { backgroundColor: "color-mix(in srgb, var(--primary) 25%, transparent)" },
  ".cwh-err-marker": { color: "var(--destructive)", fontWeight: "700", cursor: "help" },
  ".cwh-err-line": { backgroundColor: "var(--destructive-soft)" },
});

class ErrMarker extends GutterMarker {
  constructor(readonly msg: string) { super(); }
  eq(o: ErrMarker) { return o.msg === this.msg; }
  toDOM() { const s = document.createElement("span"); s.className = "cwh-err-marker"; s.textContent = "●"; s.title = this.msg; return s; }
}

export interface CodeEditorImplProps {
  value: string; onChange: (v: string) => void; language: CodeLanguage;
  error?: { line: number; msg: string } | null; label: string; indent?: number;
  onCursor?: (pos: number) => void;
  /** Focus the editor on mount with the caret at this offset (the loading textarea had focus there). */
  focusAt?: number | null;
}

/** CodeMirror 6 view. Loaded lazily by CodeEditor (its own chunk): gutter, language mode, Tab/Shift-Tab indent, error marker. */
export default function CodeEditorImpl({ value, onChange, language, error, label, indent = 2, onCursor, focusAt }: CodeEditorImplProps) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const cb = useRef({ onChange, onCursor });
  cb.current = { onChange, onCursor };
  const errC = useRef(new Compartment());
  const langC = useRef(new Compartment());

  const errExt = (e?: { line: number; msg: string } | null): Extension => {
    if (!e) return [];
    return gutter({
      class: "cwh-err-gutter",
      markers: (v) => {
        if (e.line < 1 || e.line > v.state.doc.lines) return RangeSet.empty;
        return RangeSet.of([new ErrMarker(e.msg).range(v.state.doc.line(e.line).from)]);
      },
      initialSpacer: () => new ErrMarker(""),
    });
  };

  useEffect(() => {
    const v = new EditorView({
      parent: host.current!,
      state: EditorState.create({
        doc: value,
        extensions: [
          lineNumbers(), highlightActiveLineGutter(), highlightActiveLine(), drawSelection(), history(),
          indentUnit.of(" ".repeat(indent)), EditorState.tabSize.of(indent),
          keymap.of([{ key: "Tab", run: indentMore, shift: indentLess }, ...defaultKeymap, ...historyKeymap]),
          syntaxHighlighting(highlight), theme,
          EditorView.contentAttributes.of({ "aria-label": label, "aria-multiline": "true" }),
          langC.current.of(languageExt(language)),
          errC.current.of(errExt(error)),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) cb.current.onChange(u.state.doc.toString());
            if (u.docChanged || u.selectionSet) cb.current.onCursor?.(u.state.selection.main.head);
          }),
        ],
      }),
    });
    view.current = v;
    if (focusAt != null) {
      v.dispatch({ selection: { anchor: Math.min(focusAt, v.state.doc.length) } });
      v.focus();
    }
    return () => { v.destroy(); view.current = null; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const v = view.current;
    if (v && v.state.doc.toString() !== value) v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value } });
  }, [value]);
  useEffect(() => { view.current?.dispatch({ effects: langC.current.reconfigure(languageExt(language)) }); }, [language]);
  useEffect(() => { view.current?.dispatch({ effects: errC.current.reconfigure(errExt(error)) }); }, [error?.line, error?.msg]); // eslint-disable-line react-hooks/exhaustive-deps

  return <div ref={host} className="h-full" data-testid="cm-host" />;
}
