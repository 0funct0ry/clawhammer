import type { MigrationPreview as Preview } from "../lib/migrations";

/** The no-side-effect answer to "what would be imported": what the token can see, the counts per kind (-1 = unknown) and the provider's warnings. */
export function MigrationPreview({ preview }: { preview: Preview }) {
  const c = preview.counts;
  const n = (v: number) => (v < 0 ? "?" : String(v));
  return (
    <div role="region" aria-label="Import preview" className="box" style={{ padding: 12 }}>
      <strong>{preview.name}</strong> <span className="hint">default branch {preview.default_branch || "unknown"}{preview.private ? " · private" : ""}</span>
      {preview.token_login && <div className="hint">Reading as {preview.token_login}</div>}
      <ul style={{ margin: "8px 0 0", paddingLeft: 18 }}>
        <li>{n(c.labels)} labels</li><li>{n(c.milestones)} milestones</li><li>{n(c.issues)} Issues</li><li>{n(c.pull_requests)} Pull Requests</li><li>{n(c.releases)} Releases</li>
      </ul>
      {preview.warnings.map((w) => <p key={w} role="note" className="hint">{w}</p>)}
    </div>
  );
}
