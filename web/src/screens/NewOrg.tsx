import { useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { Field } from "../components/ui/Field";
import { Input } from "../components/ui/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { reloadOrgs } from "../lib/myOrgs";
import type { OrgInfo } from "../lib/orgs";
import { useNavigate } from "../router/hooks";

const SLUG = /^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/;

/** "Create a new Organization" page (`/new/org`): URL name (a slug shared with users), display name and description; POST /orgs makes you its owner and opens it. */
export function NewOrg() {
  const navigate = useNavigate();
  const [slug, setSlug] = useState("");
  const [name, setName] = useState("");
  const [desc, setDesc] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const bad = slug !== "" && !SLUG.test(slug);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr(""); setBusy(true);
    try {
      const r = await api<OrgInfo>("POST", "/orgs", { slug, display_name: name, description: desc });
      toast(`Created Organization ${r.org.slug}`);
      void reloadOrgs();
      navigate(`/${r.org.slug}`);
    } catch (x) { setErr(errorText(x)); } finally { setBusy(false); }
  };
  return (
    <PageContainer size="narrow">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Create a new Organization</h1>
      <p className="mb-5 mt-0 text-muted-foreground">Organizations group Repositories, Teams and members.</p>
      <form onSubmit={submit} className="grid gap-4">
        <Field label="Organization name" help="Lowercase letters, digits and dashes." error={bad ? "Use lowercase letters, digits and dashes, 1–39 characters." : undefined}><Input value={slug} onChange={(e) => setSlug(e.target.value)} required /></Field>
        <Field label="Display name"><Input value={name} onChange={(e) => setName(e.target.value)} /></Field>
        <Field label="Description (optional)"><Input value={desc} onChange={(e) => setDesc(e.target.value)} /></Field>
        {err && <p role="alert" className="m-0 text-destructive">{err}</p>}
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => navigate("/")}>Cancel</Button>
          <Button type="submit" loading={busy} disabled={!slug || bad}>Create Organization</Button>
        </div>
      </form>
    </PageContainer>
  );
}
