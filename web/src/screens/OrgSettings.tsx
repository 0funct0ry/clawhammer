import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo } from "../lib/orgs";
import { useApiGet } from "../lib/useApiGet";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";
import { OrgMembersPanel } from "./OrgMembersPanel";
import { OrgTeamsPanel } from "./OrgTeamsPanel";

/** `/{org}/-/settings`: Organization settings for owners: profile and the "members can create Repositories" switch, rename (the old name redirects for 90 days), Members and Teams. Non-owners see the 404 page. */
export function OrgSettings({ org }: { org: string }) {
  const navigate = useNavigate();
  const r = useApiGet<OrgInfo>(`/orgs/${org}`);
  const [name, setName] = useState<string | null>(null);
  const [desc, setDesc] = useState<string | null>(null);
  const [newSlug, setNewSlug] = useState("");
  const [err, setErr] = useState("");
  if (r.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!r.data || !r.data.can_manage) return <NotFound />;
  const o = r.data.org;
  const run = async (fn: () => Promise<void>) => { setErr(""); try { await fn(); } catch (e) { setErr(errorText(e)); } };
  return (
    <div className="page">
      <h1 className="h1">{o.display_name || o.slug} <span className="sub">settings</span></h1>
      <p className="hint"><Link to={`/${o.slug}`}>Back to {o.slug}</Link></p>
      <FormError message={err} />
      <div className="stack">
      <Box title="Profile"><div className="form" style={{ padding: 14 }}>
        <div className="field"><label htmlFor="os-name">Display name</label><Input id="os-name" value={name ?? o.display_name} onChange={(e) => setName(e.target.value)} /></div>
        <div className="field"><label htmlFor="os-desc">Description</label><Input id="os-desc" value={desc ?? o.description} onChange={(e) => setDesc(e.target.value)} /></div>
        <label style={{ display: "flex", gap: 8, alignItems: "center" }}><input type="checkbox" defaultChecked={o.member_create} onChange={(e) => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { member_create: e.target.checked }); toast("Saved"); })} />Members can create Repositories</label>
        <div><Button variant="pri" onClick={() => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { display_name: name ?? o.display_name, description: desc ?? o.description }); toast("Saved"); })}>Save</Button></div>
      </div></Box>
      <Box title="Members"><OrgMembersPanel org={o.slug} /></Box>
      <Box title="Teams"><OrgTeamsPanel org={o.slug} /></Box>
      <Box title="Rename"><div className="row" style={{ padding: 14, gap: 8 }}>
        <Input aria-label="New name" value={newSlug} onChange={(e) => setNewSlug(e.target.value.toLowerCase())} placeholder={o.slug} />
        <Button disabled={!newSlug} onClick={() => run(async () => { await api("POST", `/orgs/${o.slug}/rename`, { slug: newSlug }); toast(`Renamed to ${newSlug}`); navigate(`/${newSlug}/-/settings`); })}>Rename</Button>
      </div><p className="hint" style={{ padding: "0 14px 14px" }}>The old name keeps redirecting for 90 days.</p></Box>
      </div>
    </div>
  );
}
