import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { CodeEditor } from "../components/ui/CodeEditor";
import { FormRow } from "../components/ui/FormRow";
import { Switch } from "../components/ui/Switch";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

type Settings = { merge_strategies: string[]; delete_branch_on_merge: boolean; template: string };
const STRATEGIES: [string, string][] = [["merge", "Create a merge commit"], ["squash", "Squash and merge"], ["rebase", "Rebase and merge"], ["ff", "Fast-forward only"]];

/**
 * Repository settings › merge strategies, "delete branch after merge" default and the Pull Request template (Markdown, edited with CodeEditor).
 * One Save sends PUT /repos/{o}/{r}/pulls/settings. At least one strategy must stay on (the server refuses none). Props: `owner`, `repo`.
 */
export function RepoPullSettingsForm({ owner, repo }: { owner: string; repo: string }) {
  const path = `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/pulls/settings`;
  const [s, setS] = useState<Settings | null>(null);
  const [saved, setSaved] = useState("");
  const [err, setErr] = useState("");
  useEffect(() => { api<Settings>("GET", path).then((r) => { setS(r); setSaved(JSON.stringify(r)); }, (e) => setErr(errorText(e))); }, [path]);
  if (!s) return <FormError message={err} />;
  const toggle = (id: string, on: boolean) => setS({ ...s, merge_strategies: on ? [...s.merge_strategies, id] : s.merge_strategies.filter((x) => x !== id) });
  const save = async () => {
    setErr("");
    try { const r = await api<Settings>("PUT", path, s); setS(r); setSaved(JSON.stringify(r)); toast("Saved"); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      {STRATEGIES.map(([id, label]) => <FormRow key={id} label={label}><Switch label={label} checked={s.merge_strategies.includes(id)} onChange={(v) => toggle(id, v)} /></FormRow>)}
      <FormRow label="Delete branch after merge" help="Default for new merges."><Switch label="Delete branch after merge" checked={s.delete_branch_on_merge} onChange={(v) => setS({ ...s, delete_branch_on_merge: v })} /></FormRow>
      <FormRow label="Pull Request template" help="Pre-fills new Pull Requests. Leave empty to use .clawhammer/pull_request_template.md.">
        <CodeEditor label="Pull Request template" language="markdown" fileName="pull_request_template.md" value={s.template} onChange={(v) => setS({ ...s, template: v })} height={200} />
      </FormRow>
      <FormError message={err} />
      <Button variant="pri" disabled={JSON.stringify(s) === saved} onClick={save}>Save merge settings</Button>
    </div>
  );
}
