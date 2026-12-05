import { capabilities } from "../lib/mcpSnippets";

/** "What an agent can do with this token": a short list derived from the chosen scopes, toolsets and read-only switch. */
export function AgentCapabilities({ scopes, toolsets, readOnly }: { scopes: string[]; toolsets: string[]; readOnly: boolean }) {
  const items = capabilities(scopes, toolsets, readOnly);
  return (
    <div className="field">
      <label>What an agent can do with this token</label>
      {items.length === 0 ? <p className="hint">Nothing yet: add the repo:read scope.</p> : <ul style={{ margin: 0, paddingLeft: 18 }}>{items.map((c) => <li key={c}>{c}</li>)}</ul>}
    </div>
  );
}
