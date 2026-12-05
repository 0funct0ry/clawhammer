import { useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { Menu } from "../components/Menu";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { INTERVALS, PROVIDERS, parseAuthorMap, type Migration, type MigrationPreview as Preview } from "../lib/migrations";
import { useNavigate } from "../router/hooks";
import { MigrationAuthorMap } from "./MigrationAuthorMap";
import { MigrationItemsPicker } from "./MigrationItemsPicker";
import { MigrationPreview } from "./MigrationPreview";

/**
 * "Migrate a Repository" (`/new/migrate`): pick the source, check what a token can see (Preview, no side
 * effects), choose what to import, map authors, and start. A Repository kept as a pull Mirror is read-only.
 * The token is sent once and stored encrypted for the migration only.
 */
export function NewMigrate() {
  const navigate = useNavigate();
  const [provider, setProvider] = useState<string>("github");
  const [url, setUrl] = useState("");
  const [token, setToken] = useState("");
  const [username, setUsername] = useState("");
  const [preview, setPreview] = useState<Preview | null>(null);
  const [owner, setOwner] = useState("");
  const [name, setName] = useState("");
  const [priv, setPriv] = useState(true);
  const [items, setItems] = useState<string[]>(["labels", "milestones", "issues", "pulls", "comments"]);
  const [map, setMap] = useState("");
  const [mirror, setMirror] = useState(false);
  const [interval, setIntervalSecs] = useState(28800);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const code = provider === "git";
  const authors = parseAuthorMap(map);
  const source = { provider, url, token, username };
  const check = async () => {
    setErr(""); setBusy(true);
    try { const p = await api<Preview>("POST", "/migrations/preview", source); setPreview(p); if (!name) setName(p.name); } catch (e) { setErr(errorText(e)); setPreview(null); } finally { setBusy(false); }
  };
  const start = async () => {
    setErr(""); setBusy(true);
    try {
      const m = await api<Migration>("POST", "/migrations", { ...source, owner, name, visibility: priv ? "private" : "public", items: code ? [] : items, authors: authors.map, as_mirror: mirror, interval });
      navigate(`/migrations/${m.id}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <PageContainer size="default">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Migrate a Repository</h1>
      <p className="sub">Import history, Issues, Pull Requests, labels and releases from another host.</p>
      <div className="form">
        <div className="field"><label>Source</label>
          <Menu label="Source" trigger={<>{PROVIDERS.find((p) => p.id === provider)?.label}</>} items={PROVIDERS.map((p) => ({ id: p.id, label: p.label, onSelect: () => { setProvider(p.id); setPreview(null); } }))} />
        </div>
        <div className="field"><label htmlFor="mig-url">Repository URL</label><Input id="mig-url" value={url} onChange={(e) => { setUrl(e.target.value); setPreview(null); }} placeholder="https://github.com/owner/name" /></div>
        <div className="field"><label htmlFor="mig-token">Access token</label><Input id="mig-token" type="password" autoComplete="off" value={token} onChange={(e) => { setToken(e.target.value); setPreview(null); }} placeholder="Optional for public Repositories" />
          <span className="hint">Used for this migration only and deleted afterwards.</span></div>
        {code && <div className="field"><label htmlFor="mig-user">Username</label><Input id="mig-user" value={username} onChange={(e) => setUsername(e.target.value)} /></div>}
        <div><Button disabled={!url.trim() || busy} onClick={check}>Check source</Button></div>
        {preview && <MigrationPreview preview={preview} />}
        <div className="field"><label htmlFor="mig-owner">Owner</label><Input id="mig-owner" value={owner} onChange={(e) => setOwner(e.target.value)} placeholder="you or an Organization (empty = you)" /></div>
        <div className="field"><label htmlFor="mig-name">Repository name</label><Input id="mig-name" value={name} onChange={(e) => setName(e.target.value)} /></div>
        <label className="row min-h-6"><input type="checkbox" checked={priv} onChange={(e) => setPriv(e.target.checked)} /> Private</label>
        {!code && <MigrationItemsPicker value={items} onChange={setItems} />}
        {!code && <MigrationAuthorMap value={map} onChange={setMap} />}
        <label className="row min-h-6"><input type="checkbox" checked={mirror} onChange={(e) => setMirror(e.target.checked)} /> Keep it as a pull Mirror (read-only, synced from the source)</label>
        {mirror && <div className="field"><label>Sync interval</label>
          <Menu label="Sync interval" trigger={<>{INTERVALS.find((i) => i.seconds === interval)?.label}</>} items={INTERVALS.map((i) => ({ id: String(i.seconds), label: i.label, onSelect: () => setIntervalSecs(i.seconds) }))} /></div>}
        <FormError message={err || authors.error || ""} />
        <div><Button variant="pri" disabled={!url.trim() || !name.trim() || busy || !!authors.error} onClick={start}>Start migration</Button></div>
      </div>
    </PageContainer>
  );
}
