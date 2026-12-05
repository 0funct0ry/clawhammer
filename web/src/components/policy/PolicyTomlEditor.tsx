/**
 * TOML text view of an Autonomy Policy. Controlled: `text` is the document, `error` the validation message to
 * show (empty when valid). The parent parses and validates; this only edits text and announces the error.
 */
export function PolicyTomlEditor({ text, error, onChange }: { text: string; error: string; onChange: (text: string) => void }) {
  return (
    <div className="field">
      <label htmlFor="policy-toml">Policy (TOML)</label>
      <textarea id="policy-toml" className="input font-mono" rows={24} spellCheck={false} aria-invalid={!!error} aria-describedby={error ? "policy-toml-err" : undefined} value={text} onChange={(e) => onChange(e.target.value)} />
      {error && <p id="policy-toml-err" role="alert" style={{ color: "var(--destructive)" }}>{error}</p>}
    </div>
  );
}
