import { lazy, Suspense, useRef, useState, type ReactNode } from "react";
import { Badge } from "./Badge";
import { cn } from "./cn";
import { eolOf, languageLabels, lineCol, type CodeLanguage } from "./codeLanguages";

// The only import of CodeMirror: a separate chunk, fetched the first time an editing surface mounts (ADR 0005).
const Impl = lazy(() => import("./CodeEditorImpl"));

export type Validate = (text: string) => { line: number; msg: string } | null | undefined;

/**
 * Code editor (CodeMirror 6, lazy-loaded). Header: file name, language badge and an `actions` slot. Body: gutter, language mode
 * (Go, YAML, TOML, Markdown, JSON, CODEOWNERS, shell) and Tab/Shift-Tab indentation; a styled textarea shows while the chunk loads.
 * Status bar: Ln/Col, indentation, encoding, EOL, and ✓/✗ from the optional `validate(text) → {line, msg}` hook, which also marks the
 * gutter. If you type in the loading textarea, CodeMirror takes over its focus and caret when it arrives, so no keystroke
 * escapes to the global shortcuts. Read-only display must use CodeView instead, so pages that only show code never load this chunk.
 */
export function CodeEditor({ value, onChange, language, fileName, validate, actions, height = 300, label }: {
  value: string; onChange: (v: string) => void; language: CodeLanguage; fileName?: string; validate?: Validate;
  actions?: ReactNode; height?: number | string; label?: string;
}) {
  const [pos, setPos] = useState(0);
  // Caret of the loading textarea while it has focus; null when it does not. Read once when CodeMirror mounts.
  const fallbackCaret = useRef<number | null>(null);
  const err = validate ? validate(value) ?? null : null;
  const { line, col } = lineCol(value, Math.min(pos, value.length));
  const name = label ?? fileName ?? "Code";
  return (
    <div className="overflow-hidden rounded-lg border border-input bg-card">
      <div className="flex items-center gap-2 border-b border-border bg-secondary/60 px-3 py-2 text-[13px]">
        <span className="font-mono font-semibold">{fileName ?? "untitled"}</span>
        <Badge variant="secondary">{languageLabels[language]}</Badge>
        {actions && <span className="ml-auto flex items-center gap-2">{actions}</span>}
      </div>
      <div style={{ height }} className="bg-[var(--code-bg)]" data-language={language}>
        <Suspense fallback={<textarea aria-label={name} value={value} onChange={(e) => { fallbackCaret.current = e.target.selectionStart; onChange(e.target.value); }}
          onFocus={(e) => { fallbackCaret.current = e.target.selectionStart; }} onSelect={(e) => { fallbackCaret.current = e.currentTarget.selectionStart; }}
          onBlur={() => { fallbackCaret.current = null; }} spellCheck={false} className="h-full w-full resize-none bg-transparent p-3 font-mono text-[12.5px] leading-6 outline-none" />}>
          <Impl value={value} onChange={onChange} language={language} error={err} label={name} onCursor={setPos} focusAt={fallbackCaret.current} />
        </Suspense>
      </div>
      <div role="status" aria-live="polite" className="flex flex-wrap items-center gap-x-4 gap-y-1 border-t border-border bg-secondary/60 px-3 py-1 font-mono text-[11px] text-muted-foreground">
        <span>Ln {line}, Col {col}</span>
        <span>Spaces: 2</span>
        <span>UTF-8</span>
        <span>{eolOf(value)}</span>
        {validate && (err
          ? <span className={cn("ml-auto text-destructive")}>✗ Line {err.line}: {err.msg}</span>
          : <span className="ml-auto text-success">✓ Valid</span>)}
      </div>
    </div>
  );
}
