import { useRef, useState } from "react";
import { api } from "../lib/api";
import { Markdown } from "./Markdown";
import { MentionAutocomplete, type Suggestion } from "./MentionAutocomplete";
import { Tabs } from "./Tabs";
import { issuesApi } from "../lib/issues";

/**
 * Markdown textarea with Write/Preview tabs. Preview renders on the server (POST /markdown) so it matches the
 * saved result, including #N and @name links for `owner/repo`. Typing `@na` or `#1` offers completions from
 * /mentionables and the Repository's Issues. ⌘/Ctrl+Enter calls `onSubmit`.
 */
export function MarkdownEditor({ value, onChange, owner, repo, onSubmit, rows = 6, placeholder, label, inputRef }: {
  value: string; onChange: (v: string) => void; owner: string; repo: string; onSubmit?: () => void;
  rows?: number; placeholder?: string; label: string; inputRef?: React.Ref<HTMLTextAreaElement>;
}) {
  const [tab, setTab] = useState<"write" | "preview">("write");
  const [html, setHtml] = useState("");
  const [sugg, setSugg] = useState<Suggestion[]>([]);
  const area = useRef<HTMLTextAreaElement | null>(null);
  const token = useRef<{ start: number; kind: string } | null>(null);

  const show = (t: "write" | "preview") => {
    setTab(t);
    if (t === "preview") api<{ html: string }>("POST", "/markdown", { text: value, owner, repo }).then((r) => setHtml(r.html)).catch(() => setHtml("<p>Preview unavailable.</p>"));
  };

  const suggest = async (text: string, caret: number) => {
    const m = /(^|[\s(])([@#])([\w-]*)$/.exec(text.slice(0, caret));
    if (!m) { token.current = null; setSugg([]); return; }
    const [, , kind, q] = m;
    token.current = { start: caret - q.length - 1, kind };
    try {
      if (kind === "@") {
        const r = await api<{ principals: { id: string; slug: string; kind: string }[] }>("GET", `/mentionables?prefix=${encodeURIComponent(q)}`);
        setSugg(r.principals.map((p) => ({ id: p.id, label: `@${p.slug}`, hint: p.kind })));
      } else {
        const r = await api<{ issues: { id: string; number: number; title: string }[] }>("GET", `${issuesApi(owner, repo)}/issues?q=${encodeURIComponent(`is:open ${q}`)}&limit=5`);
        setSugg(r.issues.map((i) => ({ id: i.id, label: `#${i.number}`, hint: i.title })));
      }
    } catch { setSugg([]); }
  };

  const pick = (s: Suggestion) => {
    const t = token.current, el = area.current;
    if (!t || !el) return;
    const next = value.slice(0, t.start) + s.label + " " + value.slice(el.selectionStart);
    onChange(next);
    setSugg([]);
    token.current = null;
  };

  return (
    <div className="mdedit">
      <Tabs variant="tabs" active={tab} onSelect={(id) => show(id as "write" | "preview")} items={[{ id: "write", label: "Write" }, { id: "preview", label: "Preview" }]} />
      {tab === "write" ? (
        <>
          <textarea
            className="input" rows={rows} placeholder={placeholder} aria-label={label} value={value}
            ref={(el) => { area.current = el; if (typeof inputRef === "function") inputRef(el); else if (inputRef) (inputRef as React.MutableRefObject<HTMLTextAreaElement | null>).current = el; }}
            onChange={(e) => { onChange(e.target.value); void suggest(e.target.value, e.target.selectionStart); }}
            onKeyDown={(e) => { if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) { e.preventDefault(); onSubmit?.(); } }}
          />
          <MentionAutocomplete items={sugg} onPick={pick} />
        </>
      ) : (
        <div className="mdprev" style={{ minHeight: rows * 20 }}>{value.trim() ? <Markdown html={html} /> : <p className="hint">Nothing to preview.</p>}</div>
      )}
    </div>
  );
}
