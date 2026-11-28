import { useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { Checkbox } from "../components/ui/Checkbox";
import { FormRow } from "../components/ui/FormRow";
import { errorText } from "../lib/errorText";
import { forkRepo } from "../lib/lifecycle";
import { useMyOrgs } from "../lib/myOrgs";
import { useUser } from "../lib/session";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { Segmented } from "../components/ui/Segmented";

/**
 * `/{owner}/{repo}/fork`: fork a Repository into your account or an Organization you can create Repositories in.
 * Owner is chosen with a segmented control (never a native select), the name defaults to the parent's, and "Copy the default
 * branch only" skips other branches and tags. A 409 (you already have a fork) is shown with the existing fork's path.
 */
export function ForkRepo({ owner, repo }: { owner: string; repo: string }) {
  const nav = useNavigate();
  const me = useUser();
  const orgs = useMyOrgs();
  const [to, setTo] = useState("");
  const [name, setName] = useState(repo);
  const [only, setOnly] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const owners = [me?.username, ...orgs.map((o) => o.slug)].filter(Boolean) as string[];
  const target = to || owners[0] || "";
  const go = async () => {
    setErr(""); setBusy(true);
    try {
      const r = await forkRepo(owner, repo, { owner: target, name, default_branch_only: only });
      toast(`Forked to ${r.repo.owner}/${r.repo.name}`);
      nav(`/${r.repo.owner}/${r.repo.name}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <div className="mx-auto max-w-xl">
        <h2 className="mb-1 text-lg">Fork {owner}/{repo}</h2>
        <p className="mb-4 text-[13px] text-muted-foreground">A fork is your own copy. It keeps the parent's visibility and you can open Pull Requests from it back to {owner}/{repo}.</p>
        <FormRow label="Owner"><Segmented label="Fork owner" value={target} onChange={setTo} options={owners.map((o) => ({ value: o, label: o }))} /></FormRow>
        <FormRow label="Name" htmlFor="fork-name"><Input id="fork-name" value={name} onChange={(e) => setName(e.target.value)} /></FormRow>
        <Checkbox id="fork-only" label="Copy the default branch only" checked={only} onChange={(e) => setOnly(e.target.checked)} />
        <FormError message={err} />
        <div className="mt-4"><Button variant="pri" disabled={busy || !name || !target} onClick={go}>Create fork</Button></div>
      </div>
    </div>
  );
}
