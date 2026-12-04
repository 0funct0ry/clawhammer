import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { CopyField } from "../components/CopyField";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { Menu } from "../components/Menu";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { INTERVALS, type Mirror } from "../lib/migrations";

/**
 * Add a pull or push Mirror to `base` (`/repos/{o}/{r}`). A pull Mirror needs an empty Repository and makes it
 * read-only; a push Mirror needs an explicit confirmation because it writes to the remote (optionally deleting refs there).
 * An ssh:// push Mirror gets a generated key: after creating, the dialog shows the public key to install on the
 * remote as a deploy key with write access. Server refusals (private address, not empty, …) show inline.
 */
export function AddMirrorDialog({ open, base, onClose, onAdded }: { open: boolean; base: string; onClose: () => void; onAdded: (m: Mirror) => void }) {
  const [direction, setDirection] = useState<"pull" | "push">("pull");
  const [url, setUrl] = useState("");
  const [username, setUsername] = useState("");
  const [token, setToken] = useState("");
  const [interval, setIntervalSecs] = useState(28800);
  const [prune, setPrune] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [metadata, setMetadata] = useState(false);
  const [pipelines, setPipelines] = useState(false);
  const [err, setErr] = useState("");
  const [created, setCreated] = useState<Mirror | null>(null);
  useEffect(() => { if (open) { setDirection("pull"); setUrl(""); setUsername(""); setToken(""); setIntervalSecs(28800); setPrune(false); setConfirm(false); setMetadata(false); setPipelines(false); setErr(""); setCreated(null); } }, [open]);
  const ssh = direction === "push" && url.trim().startsWith("ssh://");
  const save = async () => {
    setErr("");
    try {
      const m = await api<Mirror>("POST", `${base}/mirrors`, { direction, url: url.trim(), username, token: ssh ? "" : token, interval, prune: direction === "push" ? prune : undefined, confirm, sync_metadata: direction === "pull" ? metadata : undefined, trigger_pipelines: direction === "pull" ? pipelines : undefined });
      if (m.public_key) setCreated(m); else onAdded(m);
    } catch (e) { setErr(errorText(e)); }
  };
  if (created) {
    return (
      <Dialog open={open} title="Add the deploy key" onClose={() => onAdded(created)} footer={<Button variant="pri" onClick={() => onAdded(created)}>Done</Button>}>
        <p>Add this public key to <code>{created.url}</code> as a deploy key with write access:</p>
        <CopyField value={created.public_key} label="Public key" />
        <p className="hint">The private key stays on this server. The remote's host key is trusted on the first connection.</p>
      </Dialog>
    );
  }
  return (
    <Dialog open={open} title="Add Mirror" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!url.trim() || (direction === "push" && !confirm)} onClick={save}>Add Mirror</Button>
    </>}>
      <div className="form">
        <div className="field"><label>Direction</label>
          <Menu label="Direction" trigger={<>{direction === "pull" ? "Pull from a remote" : "Push to a remote"}</>} items={[
            { id: "pull", label: "Pull from a remote", onSelect: () => setDirection("pull") }, { id: "push", label: "Push to a remote", onSelect: () => setDirection("push") }]} /></div>
        <div className="field"><label htmlFor="mir-url">Remote URL</label><Input id="mir-url" value={url} onChange={(e) => setUrl(e.target.value)} placeholder={direction === "push" ? "https://… or ssh://git@host/path.git" : "https://example.com/owner/name.git"} /></div>
        {!ssh && <div className="field"><label htmlFor="mir-token">Access token</label><Input id="mir-token" type="password" autoComplete="off" value={token} onChange={(e) => setToken(e.target.value)} placeholder="Optional for public remotes" /></div>}
        <div className="field"><label htmlFor="mir-user">Username</label><Input id="mir-user" value={username} onChange={(e) => setUsername(e.target.value)} /></div>
        <div className="field"><label>Sync interval</label>
          <Menu label="Sync interval" trigger={<>{INTERVALS.find((i) => i.seconds === interval)?.label}</>} items={INTERVALS.map((i) => ({ id: String(i.seconds), label: i.label, onSelect: () => setIntervalSecs(i.seconds) }))} /></div>
        {direction === "pull" && <>
          <label className="row"><input type="checkbox" checked={metadata} onChange={(e) => setMetadata(e.target.checked)} /> Also sync Issues and Pull Requests (GitHub, Gitea or Forgejo)</label>
          <label className="row"><input type="checkbox" checked={pipelines} onChange={(e) => setPipelines(e.target.checked)} /> Run Pipelines on synced pushes (without Secrets)</label>
        </>}
        {direction === "push" && <>
          <label className="row"><input type="checkbox" checked={prune} onChange={(e) => setPrune(e.target.checked)} /> Delete remote branches and tags this Repository does not have</label>
          <label className="row"><input type="checkbox" checked={confirm} onChange={(e) => setConfirm(e.target.checked)} /> I understand this writes to the remote and may overwrite it</label>
        </>}
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
