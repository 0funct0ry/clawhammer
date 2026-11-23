import { useRef, useState, type ReactNode } from "react";
import { api } from "../lib/api";
import { issuesApi } from "../lib/issues";
import { insert, link, prefixLines, suggestion as suggestionEdit, wrap, type Edit } from "../lib/markdownFormat";
import { Icon, type IconName } from "../icons/Icon";
import { Markdown } from "./Markdown";
import { MentionAutocomplete, type Suggestion } from "./MentionAutocomplete";
import { Tabs } from "./ui/Tabs";
import { cn } from "./ui/cn";

type ToolId = "heading" | "bold" | "italic" | "quote" | "code" | "link" | "ul" | "ol" | "task" | "mention" | "ref" | "suggest";
const TOOLS: { id: ToolId; icon: IconName; label: string }[] = [
  { id: "heading", icon: "heading", label: "Heading" }, { id: "bold", icon: "bold", label: "Bold" }, { id: "italic", icon: "italic", label: "Italic" },
  { id: "quote", icon: "quote", label: "Quote" }, { id: "code", icon: "code", label: "Code" }, { id: "link", icon: "link", label: "Link" },
  { id: "ul", icon: "list", label: "Bulleted list" }, { id: "ol", icon: "sort", label: "Numbered list" }, { id: "task", icon: "listChecks", label: "Task list" },
  { id: "mention", icon: "at", label: "Mention a user" }, { id: "ref", icon: "hash", label: "Reference an Issue or Pull Request" },
];

/**
 * Markdown editor: Write/Preview tabs, a formatting toolbar (heading, bold, italic, quote, code, link, lists, task list, @mention,
 * #reference and, with `suggest`, "Insert suggestion" for review comments), body padding and `minHeight`, and a footer
 * with an attach hint and an `actions` slot. Preview renders on the server (POST /markdown) so it matches the saved result
 * (#N and @name links for `owner/repo`). Typing `@na` or `#1` offers completions. ⌘/Ctrl+Enter calls `onSubmit`.
 * `onFiles` receives files pasted or dropped on the text area (wired by attachments later; ignored when absent).
 */
export function MarkdownEditor({ value, onChange, owner, repo, onSubmit, rows = 6, minHeight, placeholder, label, inputRef, suggest = false, actions, onFiles }: {
  value: string; onChange: (v: string) => void; owner: string; repo: string; onSubmit?: () => void;
  rows?: number; minHeight?: number; placeholder?: string; label: string; inputRef?: React.Ref<HTMLTextAreaElement>;
  suggest?: boolean; actions?: ReactNode; onFiles?: (files: File[]) => void;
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

  const apply = (fn: (t: string, s: number, e: number) => Edit) => {
    const el = area.current;
    if (!el) return;
    const r = fn(value, el.selectionStart, el.selectionEnd);
    onChange(r.text);
    requestAnimationFrame(() => { el.focus(); el.setSelectionRange(r.start, r.end); });
  };
  const run = (id: ToolId) => {
    switch (id) {
      case "heading": return apply((t, s, e) => prefixLines(t, s, e, "### "));
      case "bold": return apply((t, s, e) => wrap(t, s, e, "**"));
      case "italic": return apply((t, s, e) => wrap(t, s, e, "_"));
      case "quote": return apply((t, s, e) => prefixLines(t, s, e, "> "));
      case "code": return apply((t, s, e) => (t.slice(s, e).includes("\n") ? wrap(t, s, e, "```\n", "\n```") : wrap(t, s, e, "`")));
      case "link": return apply(link);
      case "ul": return apply((t, s, e) => prefixLines(t, s, e, "- "));
      case "ol": return apply((t, s, e) => prefixLines(t, s, e, (i) => `${i + 1}. `));
      case "task": return apply((t, s, e) => prefixLines(t, s, e, "- [ ] "));
      case "mention": return apply((t, s, e) => insert(t, s, e, "@"));
      case "ref": return apply((t, s, e) => insert(t, s, e, "#"));
      case "suggest": return apply(suggestionEdit);
    }
  };

  const completions = async (text: string, caret: number) => {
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
    onChange(value.slice(0, t.start) + s.label + " " + value.slice(el.selectionStart));
    setSugg([]);
    token.current = null;
  };

  const files = (list: FileList | null | undefined, e: React.SyntheticEvent) => {
    if (!onFiles || !list || list.length === 0) return;
    e.preventDefault();
    onFiles([...list]);
  };
  const tools = suggest ? [...TOOLS, { id: "suggest" as const, icon: "diff" as IconName, label: "Insert suggestion" }] : TOOLS;

  return (
    <div className="mdedit overflow-hidden rounded-lg border border-input bg-card">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-secondary/50 pr-2">
        <Tabs label="Editor mode" value={tab} onChange={(id) => show(id as "write" | "preview")} tabs={[{ id: "write", label: "Write" }, { id: "preview", label: "Preview" }]} />
        {tab === "write" && (
          <div role="toolbar" aria-label="Formatting" className="flex flex-wrap items-center gap-0.5">
            {tools.map((t) => (
              <button key={t.id} type="button" aria-label={t.label} title={t.label} onClick={() => run(t.id)}
                className={cn("grid size-7 cursor-pointer place-items-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground", t.id === "suggest" && "text-agent")}>
                <Icon name={t.icon} size={15} />
              </button>
            ))}
          </div>
        )}
      </div>
      {tab === "write" ? (
        <div className="p-4">
          <textarea
            className="block w-full resize-y bg-transparent text-[13px] leading-6 outline-none placeholder:text-subtle" rows={rows} style={{ minHeight }} placeholder={placeholder} aria-label={label} value={value}
            ref={(el) => { area.current = el; if (typeof inputRef === "function") inputRef(el); else if (inputRef) (inputRef as React.MutableRefObject<HTMLTextAreaElement | null>).current = el; }}
            onChange={(e) => { onChange(e.target.value); void completions(e.target.value, e.target.selectionStart); }}
            onKeyDown={(e) => { if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) { e.preventDefault(); onSubmit?.(); } }}
            onPaste={(e) => files(e.clipboardData?.files, e)}
            onDrop={(e) => files(e.dataTransfer?.files, e)}
            onDragOver={(e) => { if (onFiles) e.preventDefault(); }}
          />
          <MentionAutocomplete items={sugg} onPick={pick} />
        </div>
      ) : (
        <div className="mdprev p-4" style={{ minHeight: minHeight ?? rows * 24 }}>{value.trim() ? <Markdown html={html} /> : <p className="text-muted-foreground">Nothing to preview.</p>}</div>
      )}
      <div className="flex items-center justify-between gap-2 border-t border-border-subtle px-3 py-2 text-xs text-muted-foreground">
        <span className="inline-flex items-center gap-1.5"><Icon name="paperclip" size={13} />Attach files by dragging or pasting · Markdown supported</span>
        {actions && <span className="flex items-center gap-2">{actions}</span>}
      </div>
    </div>
  );
}
