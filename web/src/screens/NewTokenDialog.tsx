import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Token } from "../lib/repos";

const SCOPES: [string, string][] = [
  ["repo:read", "Clone and read Repositories"], ["repo:write", "Push to Repositories"], ["repo:admin", "Change Repository settings"],
  ["issues:write", "Create and edit Issues"], ["pipelines:write", "Run Pipelines"], ["mcp", "Use the MCP server"],
];

/** Dialog to create a Personal Access Token: a name and scope checkboxes (repo:read and repo:write preselected). Calls `onCreated` with the token and its one-time secret. */
export function NewTokenDialog({ open, onClose, onCreated }: { open: boolean; onClose: () => void; onCreated: (t: Token, secret: string) => void }) {
  const [name, setName] = useState("");
  const [scopes, setScopes] = useState<string[]>(["repo:read", "repo:write"]);
  const [err, setErr] = useState("");
  const toggle = (s: string) => setScopes((cur) => (cur.includes(s) ? cur.filter((x) => x !== s) : [...cur, s]));
  const create = async () => {
    setErr("");
    try {
      const r = await api<{ token: Token; secret: string }>("POST", "/user/tokens", { name, scopes });
      setName("");
      onCreated(r.token, r.secret);
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title="New token" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!name.trim() || scopes.length === 0} onClick={create}>Create token</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="nt-name">Name</label><Input id="nt-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="laptop" /></div>
        <div className="field"><label>Scopes</label>
          {SCOPES.map(([s, d]) => (
            <label key={s} style={{ display: "flex", gap: 8, alignItems: "center", padding: "3px 0" }}>
              <input type="checkbox" checked={scopes.includes(s)} onChange={() => toggle(s)} aria-label={s} /><code>{s}</code><span className="hint">{d}</span>
            </label>
          ))}
        </div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
