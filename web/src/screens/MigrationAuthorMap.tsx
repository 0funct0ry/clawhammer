import { parseAuthorMap } from "../lib/migrations";

/**
 * Author mapping: one `remote=local` pair per line. Unmapped remote authors are credited to the
 * "ghost" user with their original name kept as provenance; nothing is matched by name automatically.
 * Shows the first malformed line inline.
 */
export function MigrationAuthorMap({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const { error } = parseAuthorMap(value);
  return (
    <div className="field">
      <label htmlFor="mig-map">Map authors to local users</label>
      <textarea id="mig-map" rows={3} value={value} onChange={(e) => onChange(e.target.value)} placeholder={"octocat=daniel"} style={{ width: "100%" }} />
      <span className="hint">One remote=local pair per line. Everyone else is shown as ghost, with the original author kept.</span>
      {error && <p role="alert" style={{ color: "var(--destructive)" }}>{error}</p>}
    </div>
  );
}
