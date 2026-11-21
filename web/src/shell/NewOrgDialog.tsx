import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";

const SLUG = /^[a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?$/;

/**
 * "New Organization" dialog (mock): URL name (a slug shared with Users, SPEC §6.1),
 * display name and description. Creating only raises a toast in M1; real creation
 * arrives in M6.
 */
export function NewOrgDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [slug, setSlug] = useState("");
  const bad = slug !== "" && !SLUG.test(slug);
  return (
    <Dialog open={open} title="New Organization" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!slug || bad} onClick={() => { toast(`Would create Organization ${slug}`); onClose(); }}>Create Organization</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="no-slug">Organization name</label><Input id="no-slug" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase())} placeholder="northwind" aria-invalid={bad} />
          <div className="hint" style={{ marginTop: 4, color: bad ? "var(--err)" : undefined }}>{bad ? "Use lowercase letters, digits and hyphens, starting and ending with a letter or digit." : <>Your Repositories will live at <code>/{slug || "name"}/…</code>. Names are shared with Users and Agents.</>}</div></div>
        <div className="field"><label htmlFor="no-disp">Display name</label><Input id="no-disp" placeholder="Northwind Labs" /></div>
        <div className="field"><label htmlFor="no-desc">Description</label><Input id="no-desc" /></div>
      </div>
    </Dialog>
  );
}
