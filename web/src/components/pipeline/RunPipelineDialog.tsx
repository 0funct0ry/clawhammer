import { useEffect, useMemo, useState } from "react";
import { RunInputField, type ManualInput } from "./RunInputField";
import { toast } from "../toastBus";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Select } from "../ui/Select";
import { api, ApiError } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { pipelinesApi, type PipelineDetail, type PipelineSummary } from "../../lib/pipelines";
import { repoApi } from "../../lib/browse";
import type { RunJson } from "../../lib/runs";
import { useApiGet } from "../../lib/useApiGet";
import { useNavigate } from "../../router/hooks";

/**
 * "Run Pipeline" dialog (mockup): choose one of the manual-capable Pipelines, a branch or tag, and fill the inputs generated
 * from `on.manual.inputs` (required marks, defaults, descriptions). Submitting starts a Run and opens its page; the server's
 * 422 input errors are shown under the matching field.
 */
export function RunPipelineDialog({ owner, repo, open, onClose, defaultRef }: { owner: string; repo: string; open: boolean; onClose: () => void; defaultRef?: string }) {
  const list = useApiGet<{ pipelines: PipelineSummary[] }>(open ? pipelinesApi(owner, repo) : null);
  const branches = useApiGet<{ items: { name: string }[] }>(open ? `${repoApi(owner, repo)}/refs/branches` : null);
  const tags = useApiGet<{ items: { name: string }[] }>(open ? `${repoApi(owner, repo)}/refs/tags` : null);
  const manual = useMemo(() => (list.data?.pipelines ?? []).filter((p) => p.valid && p.triggers.length === 0 || p.triggers.includes("manual")), [list.data]);
  const [stem, setStem] = useState("");
  const [ref, setRef] = useState(defaultRef ?? "");
  const [values, setValues] = useState<Record<string, string>>({});
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const go = useNavigate();
  const current = stem || manual[0]?.stem || "";
  const detail = useApiGet<PipelineDetail>(open && current ? `${pipelinesApi(owner, repo)}/${encodeURIComponent(current)}` : null);
  const inputs = (detail.data?.model?.on?.manual?.inputs ?? {}) as Record<string, ManualInput>;
  const defaults = useMemo(() => Object.fromEntries(Object.entries(inputs).map(([k, sp]) => [k, sp.default === undefined || sp.default === null ? "" : String(sp.default)])), [detail.data]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { setValues({}); setErrors({}); }, [current]);
  const val = (k: string) => values[k] ?? defaults[k] ?? "";
  const refs = [...(branches.data?.items ?? []).map((b) => ({ value: b.name, label: `branch: ${b.name}` })), ...(tags.data?.items ?? []).map((t) => ({ value: t.name, label: `tag: ${t.name}` }))];
  const submit = async () => {
    setBusy(true);
    setErrors({});
    try {
      const run = await api<RunJson>("POST", `/repos/${owner}/${repo}/pipelines/${encodeURIComponent(current)}/runs`, { ref: ref || undefined, inputs: Object.fromEntries(Object.keys(inputs).map((k) => [k, val(k)]).filter(([, v]) => v !== "")) });
      toast(`Started Run #${run.number}`);
      onClose();
      go(`/${owner}/${repo}/runs/${run.number}`);
    } catch (e) {
      const msg = errorText(e);
      const name = e instanceof ApiError ? Object.keys(inputs).find((k) => msg.includes(k)) : undefined;
      if (name) setErrors({ [name]: msg }); else toast(msg, "error");
    } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Run Pipeline" description="Start a Pipeline by hand on a branch or tag." onClose={() => !busy && onClose()}
      footer={<><Button variant="outline" onClick={onClose} disabled={busy}>Cancel</Button><Button onClick={submit} disabled={busy || !current}>Run Pipeline</Button></>}>
      {list.data && manual.length === 0 ? <p className="text-[13px]">No Pipeline can be started manually. Add <code>manual</code> to a Pipeline&apos;s <code>on</code> list, or leave <code>on</code> out.</p> : (
        <div className="flex flex-col gap-3">
          <Field label="Pipeline"><div><Select label="Pipeline" value={current} onChange={setStem} options={manual.map((p) => ({ value: p.stem, label: p.name || p.stem }))} /></div></Field>
          <Field label="Branch or tag"><div><Select label="Branch or tag" value={ref} onChange={setRef} options={refs} placeholder="Default branch" /></div></Field>
          {Object.entries(inputs).map(([k, s]) => <RunInputField key={k} name={k} spec={s} value={val(k)} onChange={(v) => setValues({ ...values, [k]: v })} error={errors[k]} />)}
        </div>
      )}
    </Dialog>
  );
}
