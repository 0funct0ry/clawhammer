import { useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { Checkbox } from "../components/ui/Checkbox";
import { Field } from "../components/ui/Field";
import { Input } from "../components/ui/Input";
import { RadioCard } from "../components/ui/RadioCard";
import { Select } from "../components/ui/Select";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useMyOrgs } from "../lib/myOrgs";
import type { RepoResponse } from "../lib/repos";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";

/**
 * "Create a new Repository" page (`/new/repo`): owner (you or an Organization you belong to), name, description, visibility cards
 * and the "Add a README file" option, posted to POST /repos or POST /orgs/{org}/repos. An optional template (`owner/name`, prefilled from
 * the `?template=` query that "Use this template" links to) replaces the README option: the new Repository starts as one commit with the
 * template's files and labels. Label set, .gitignore, license and AGENTS.md appear here once the server supports them. Internal visibility is offered for Organization owners only.
 */
export function NewRepo() {
  const me = useUser();
  const orgs = useMyOrgs();
  const navigate = useNavigate();
  const [owner, setOwner] = useState(() => new URLSearchParams(window.location.search).get("owner") ?? "");
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [vis, setVis] = useState("private");
  const [readme, setReadme] = useState(true);
  const [template, setTemplate] = useState(() => new URLSearchParams(window.location.search).get("template") ?? "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const target = owner || me?.username || "";
  const isOrg = orgs.some((o) => o.slug === target);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr(""); setBusy(true);
    try {
      const v = vis === "internal" && !isOrg ? "private" : vis;
      const r = await api<RepoResponse>("POST", isOrg ? `/orgs/${target}/repos` : "/repos", { name, description, visibility: v, readme: template ? false : readme, template: template || undefined });
      toast(`Created ${r.repo.owner}/${r.repo.name}`);
      navigate(`/${r.repo.owner}/${r.repo.name}`);
    } catch (x) { setErr(errorText(x)); } finally { setBusy(false); }
  };
  return (
    <PageContainer size="narrow">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Create a new Repository</h1>
      <p className="mb-5 mt-0 text-muted-foreground">A Repository holds your code, Issues and Pull Requests. Already have one elsewhere? <a href="/new/migrate" onClick={(e) => { e.preventDefault(); navigate("/new/migrate"); }}>Migrate a Repository</a>.</p>
      <form onSubmit={submit} className="grid gap-4">
        <div className="grid gap-4 sm:grid-cols-[200px_1fr]">
          <Field label="Owner"><Select label="Owner" value={target} onChange={setOwner} options={[{ value: me?.username ?? "", label: me?.username ?? "" }, ...orgs.map((o) => ({ value: o.slug, label: o.slug }))]} /></Field>
          <Field label="Repository name" help="Great Repository names are short and memorable."><Input value={name} onChange={(e) => setName(e.target.value)} placeholder="my-service" required /></Field>
        </div>
        <Field label="Description (optional)"><Input value={description} onChange={(e) => setDescription(e.target.value)} /></Field>
        <fieldset className="m-0 grid gap-2 border-0 p-0">
          <legend className="mb-1 font-semibold">Visibility</legend>
          <RadioCard name="vis" value="public" checked={vis === "public"} onChange={setVis} title="Public" description="Anyone can see this Repository." />
          {isOrg && <RadioCard name="vis" value="internal" checked={vis === "internal"} onChange={setVis} title="Internal" description="Signed-in users can see it." />}
          <RadioCard name="vis" value="private" checked={vis === "private"} onChange={setVis} title="Private" description="Only you and people you grant access." />
        </fieldset>
        <Field label="Template (optional)" help="Start from a template Repository, as owner/name. Its files and labels are copied into one initial commit."><Input value={template} onChange={(e) => setTemplate(e.target.value.trim())} placeholder="owner/template-name" /></Field>
        {!template && <div className="border-t border-border pt-4"><b>Initialize this Repository</b><div className="mt-2"><Checkbox label="Add a README file" checked={readme} onChange={(e) => setReadme(e.target.checked)} /></div></div>}
        {err && <p role="alert" className="m-0 text-destructive">{err}</p>}
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => navigate("/")}>Cancel</Button>
          <Button type="submit" loading={busy} disabled={!name}>Create Repository</Button>
        </div>
      </form>
    </PageContainer>
  );
}
