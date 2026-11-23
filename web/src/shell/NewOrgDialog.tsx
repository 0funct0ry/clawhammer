import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo } from "../lib/orgs";
import { useNavigate } from "../router/hooks";

const SLUG = /^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/;

/**
 * "New Organization" dialog: URL name (a slug shared with Users, SPEC §6.1), display name and
 * description. Creates it with POST /orgs (you become its owner) and opens its page. Props: `open`,
 * `onClose`, and optional `onCreated` so the account switcher can refresh.
 */
export function NewOrgDialog({ open, onClose, onCreated }: { open: boolean; onClose: () => void; onCreated?: () => void }) {
  const navigate = useNavigate();
  const [slug, setSlug] = useState("");
  const [name, setName] = useState("");
  const [desc, setDesc] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const bad = slug !== "" && !SLUG.test(slug);
  const create = async () => {
    setErr(""); setBusy(true);
    try {
      const r = await api<OrgInfo>("POST", "/orgs", { slug, display_name: name, description: desc });
      toast(`Created Organization ${r.org.slug}`);
      setSlug(""); setName(""); setDesc("");
      onCreated?.();
      onClose();
      navigate(`/${r.org.slug}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="New Organization" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!slug || bad || busy} onClick={create}>Create Organization</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="no-slug">Organization name</label><Input id="no-slug" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase())} placeholder="acme" aria-invalid={bad} />
          <div className="hint" style={{ marginTop: 4, color: bad ? "var(--destructive)" : undefined }}>{bad ? "Use lowercase letters, digits and hyphens, starting and ending with a letter or digit." : <>Your Repositories will live at <code>/{slug || "name"}/…</code>. Names are shared with Users and Agents.</>}</div></div>
        <div className="field"><label htmlFor="no-disp">Display name</label><Input id="no-disp" value={name} onChange={(e) => setName(e.target.value)} placeholder="Northwind Labs" /></div>
        <div className="field"><label htmlFor="no-desc">Description</label><Input id="no-desc" value={desc} onChange={(e) => setDesc(e.target.value)} /></div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
