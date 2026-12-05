import { useEffect, useMemo, useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Segmented } from "../components/ui/Segmented";
import { Select } from "../components/ui/Select";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { buildSnippet, CLIENTS, PRESETS, TOKEN_PLACEHOLDER, TOOLSETS, type AgentClient, type AgentPreset, type AgentTransport } from "../lib/mcpSnippets";
import type { Repo, Token } from "../lib/repos";
import { useUser } from "../lib/session";
import { AgentCapabilities } from "./AgentCapabilities";
import { AgentSnippet } from "./AgentSnippet";

const EXTRA_SCOPES = ["repo:admin", "issues:write", "pipelines:write", "repo:write"];

/**
 * Settings › Tokens › "Use with an agent": choose a client (Claude Code, Codex, Cursor, generic),
 * a transport (HTTP or stdio), a preset (Read-only, Read & write, Custom), optional toolsets and an
 * optional Repository restriction, then see the matching config snippet. The snippet starts with the
 * placeholder `<YOUR_TOKEN>`; "Generate token and snippet" creates a Personal Access Token through the
 * normal token API (name `mcp-<client>`, 90 days) and inlines it once. After generation the preset and
 * Repository controls are locked, since the token's scopes are fixed. `serverUrl` and `path` come from
 * the server (location origin and /meta); `onCreated` lets the parent refresh its token list.
 */
export function UseWithAgentDialog({ open, onClose, serverUrl, path, onCreated }: { open: boolean; onClose: () => void; serverUrl: string; path?: string; onCreated?: (t: Token) => void }) {
  const me = useUser();
  const [client, setClient] = useState<AgentClient>("claude-code");
  const [transport, setTransport] = useState<AgentTransport>("http");
  const [preset, setPreset] = useState<AgentPreset>("read");
  const [custom, setCustom] = useState<string[]>(["repo:read"]);
  const [toolsets, setToolsets] = useState<string[]>([]);
  const [access, setAccess] = useState("all");
  const [mine, setMine] = useState<Repo[]>([]);
  const [picked, setPicked] = useState<string[]>([]);
  const [secret, setSecret] = useState<string | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => { if (open && access === "selected" && me) api<{ repos: Repo[] }>("GET", `/repos?owner=${encodeURIComponent(me.username)}`).then((r) => setMine(r.repos), () => setMine([])); }, [open, access, me]);
  const scopes = useMemo(() => (preset === "custom" ? ["mcp", ...custom] : PRESETS.find((p) => p.value === preset)!.scopes), [preset, custom]);
  const readOnly = !scopes.some((s) => s === "repo:write" || s === "issues:write" || s === "pipelines:write");
  const parts = buildSnippet({ client, transport, serverUrl, path, token: secret ?? TOKEN_PLACEHOLDER, toolsets, readOnly: preset === "read" });
  const flip = (list: string[], v: string) => (list.includes(v) ? list.filter((x) => x !== v) : [...list, v]);
  const generate = async () => {
    setErr("");
    try {
      const r = await api<{ token: Token; secret: string }>("POST", "/user/tokens", { name: `mcp-${client}`, scopes, expires_at: new Date(Date.now() + 90 * 864e5).toISOString(), ...(access === "selected" && { repo_ids: picked }) });
      setSecret(r.secret);
      onCreated?.(r.token);
    } catch (e) { setErr(errorText(e)); }
  };
  const close = () => { setSecret(null); setErr(""); onClose(); };
  const locked = secret !== null;
  return (
    <Dialog open={open} title="Use with an agent" onClose={close} footer={<>
      <Button onClick={close}>{locked ? "Done" : "Cancel"}</Button>
      {!locked && <Button variant="pri" disabled={access === "selected" && picked.length === 0} onClick={generate}>Generate token and snippet</Button>}
    </>}>
      <div className="form">
        <div className="field"><label>Client</label><Select label="Client" value={client} onChange={(v) => setClient(v as AgentClient)} options={CLIENTS} /></div>
        <div className="field"><label>Transport</label><Segmented label="Transport" value={transport} onChange={(v) => setTransport(v as AgentTransport)} options={[{ value: "http", label: "HTTP" }, { value: "stdio", label: "stdio" }]} /></div>
        {!locked && <>
          <div className="field"><label>Permissions</label><Select label="Permissions" value={preset} onChange={(v) => setPreset(v as AgentPreset)} options={PRESETS.map((p) => ({ value: p.value, label: p.label }))} />
            {preset === "custom" && EXTRA_SCOPES.map((s) => (
              <label key={s} style={{ display: "flex", gap: 8, alignItems: "center", padding: "3px 0" }}><input type="checkbox" aria-label={s} checked={custom.includes(s)} onChange={() => setCustom((c) => flip(c, s))} /><code>{s}</code></label>
            ))}
          </div>
          <div className="field"><label>Repository access</label>
            <Segmented label="Repository access" value={access} onChange={setAccess} options={[{ value: "all", label: "All repositories" }, { value: "selected", label: "Selected" }]} />
            {access === "selected" && mine.map((r) => (
              <label key={r.id} style={{ display: "flex", gap: 8, alignItems: "center", padding: "3px 0" }}><input type="checkbox" aria-label={r.name} checked={picked.includes(r.id)} onChange={() => setPicked((c) => flip(c, r.id))} />{r.name}</label>
            ))}
          </div>
        </>}
        <div className="field"><label>Tool groups (none ticked: all)</label>
          <div className="row" style={{ flexWrap: "wrap", gap: 12 }}>{TOOLSETS.map((g) => (
            <label key={g} style={{ display: "flex", gap: 6, alignItems: "center" }}><input type="checkbox" aria-label={g} checked={toolsets.includes(g)} onChange={() => setToolsets((c) => flip(c, g))} />{g}</label>
          ))}</div>
        </div>
        <AgentCapabilities scopes={scopes} toolsets={toolsets} readOnly={preset === "read"} />
        {locked && <p className="hint">Token <code>mcp-{client}</code> created with scopes {scopes.join(", ")}. {readOnly ? "" : "Revoke it under Settings › Tokens when you no longer need it."}</p>}
        <AgentSnippet parts={parts} secretShown={locked} />
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
