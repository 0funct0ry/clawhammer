import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { Segmented } from "../components/ui/Segmented";
import { Select } from "../components/ui/Select";
import { useUser } from "../lib/session";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Repo, Token } from "../lib/repos";

const EXPIRY = [{ value: "30", label: "30 days" }, { value: "90", label: "90 days" }, { value: "365", label: "1 year" }, { value: "0", label: "No expiry" }];

const SCOPES: [string, string][] = [
  ["repo:read", "Clone and read Repositories"], ["repo:write", "Push to Repositories"], ["repo:admin", "Change Repository settings"],
  ["issues:write", "Create and edit Issues"], ["pipelines:write", "Run Pipelines"], ["mcp", "Use the MCP server"],
];

/** Dialog to create a Personal Access Token: a name, an expiry, repository access (all, or selected Repositories) and scope checkboxes (repo:read and repo:write preselected). Calls `onCreated` with the token and its one-time secret. */
export function NewTokenDialog({ open, onClose, onCreated }: { open: boolean; onClose: () => void; onCreated: (t: Token, secret: string) => void }) {
  const [name, setName] = useState("");
  const [scopes, setScopes] = useState<string[]>(["repo:read", "repo:write"]);
  const me = useUser();
  const [days, setDays] = useState("90");
  const [access, setAccess] = useState("all");
  const [mine, setMine] = useState<Repo[]>([]);
  const [picked, setPicked] = useState<string[]>([]);
  const [err, setErr] = useState("");
  useEffect(() => { if (open && access === "selected" && me) api<{ repos: Repo[] }>("GET", `/repos?owner=${encodeURIComponent(me.username)}`).then((r) => setMine(r.repos), () => setMine([])); }, [open, access, me]);
  const toggle = (s: string) => setScopes((cur) => (cur.includes(s) ? cur.filter((x) => x !== s) : [...cur, s]));
  const create = async () => {
    setErr("");
    try {
      const r = await api<{ token: Token; secret: string }>("POST", "/user/tokens", { name, scopes, ...(days !== "0" && { expires_at: new Date(Date.now() + Number(days) * 864e5).toISOString() }), ...(access === "selected" && { repo_ids: picked }) });
      setName("");
      onCreated(r.token, r.secret);
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title="New token" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!name.trim() || scopes.length === 0 || (access === "selected" && picked.length === 0)} onClick={create}>Create token</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="nt-name">Name</label><Input id="nt-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="laptop" /></div>
        <div className="field"><label>Expiry</label><Select label="Expiry" value={days} onChange={setDays} options={EXPIRY} /></div>
        <div className="field"><label>Repository access</label>
          <Segmented label="Repository access" value={access} onChange={setAccess} options={[{ value: "all", label: "All repositories" }, { value: "selected", label: "Selected" }]} />
          {access === "selected" && mine.map((r) => (
            <label key={r.id} style={{ display: "flex", gap: 8, alignItems: "center", padding: "3px 0" }}>
              <input type="checkbox" checked={picked.includes(r.id)} aria-label={r.name} onChange={() => setPicked((cur) => (cur.includes(r.id) ? cur.filter((x) => x !== r.id) : [...cur, r.id]))} />{r.name}
            </label>
          ))}
        </div>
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
