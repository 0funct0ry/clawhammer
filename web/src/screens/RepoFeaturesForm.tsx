import { useEffect, useState } from "react";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { FormRow } from "../components/ui/FormRow";
import { Switch } from "../components/ui/Switch";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { RepoFeatures } from "../lib/repos";

const ROWS: [keyof RepoFeatures, string, string][] = [
  ["issues", "Issues", "The Issues tab and new Issues."], ["pulls", "Pull Requests", "The Pull Requests tab and new Pull Requests."],
  ["releases", "Releases", "The Releases tab."], ["pipelines", "Pipelines", "The Runs tab."],
];

/** Repository settings › Features: one Switch per feature (Issues, Pull Requests, Releases, Pipelines). Each change saves at once with PUT /repos/{o}/{r}/features and removes or restores the tab in the Repository header. Props: `owner`, `repo`. */
export function RepoFeaturesForm({ owner, repo }: { owner: string; repo: string }) {
  const path = `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/features`;
  const [f, setF] = useState<RepoFeatures | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => { api<RepoFeatures>("GET", path).then(setF, (e) => setErr(errorText(e))); }, [path]);
  const set = async (k: keyof RepoFeatures, v: boolean) => {
    if (!f) return;
    const next = { ...f, [k]: v };
    setErr("");
    try { await api("PUT", path, next); setF(next); toast("Saved"); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <FormError message={err} />
      {f && ROWS.map(([k, label, help]) => <FormRow key={k} label={label} help={help}><Switch label={label} checked={f[k]} onChange={(v) => set(k, v)} /></FormRow>)}
    </div>
  );
}
