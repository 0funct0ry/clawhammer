import type { SnippetPart } from "../lib/mcpSnippets";
import { CopyField } from "../components/CopyField";

/**
 * Renders the parts of an MCP client snippet, each in a read-only block with its own title and
 * Copy button. `secretShown` adds the "shown once" warning (the snippet holds a real token).
 * Multi-line text is shown in a <pre>; the Copy button always copies the whole part.
 */
export function AgentSnippet({ parts, secretShown }: { parts: SnippetPart[]; secretShown: boolean }) {
  return (
    <div className="stack" style={{ gap: 10 }}>
      {secretShown && <p role="alert" className="hint" style={{ color: "var(--destructive)" }}>This token is shown once. Copy the snippet now; it cannot be read back.</p>}
      {parts.map((p) => (
        <div key={p.title} className="field">
          <label>{p.title}</label>
          {p.text.includes("\n")
            ? <><pre className="mono" aria-label={p.title} style={{ margin: 0, padding: 8, overflowX: "auto", whiteSpace: "pre-wrap", wordBreak: "break-all" }}>{p.text}</pre><CopyField label={`${p.title} text`} value={p.text} /></>
            : <CopyField label={p.title} value={p.text} />}
        </div>
      ))}
    </div>
  );
}
