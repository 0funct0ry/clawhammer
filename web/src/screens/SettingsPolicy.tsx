import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { PolicyDenialFeed } from "../components/policy/PolicyDenialFeed";
import { PolicyExplainer } from "../components/policy/PolicyExplainer";
import { PolicyForm } from "../components/policy/PolicyForm";
import { PolicyTomlEditor } from "../components/policy/PolicyTomlEditor";
import { toast } from "../components/toastBus";
import { api, ApiError } from "../lib/api";
import { errorText } from "../lib/errorText";
import { diffFromDefaults, fromToml, toToml, validatePolicy, type PolicyDoc, type PolicyResponse } from "../lib/policy";
import { useApiGet } from "../lib/useApiGet";

const overrides = (doc: PolicyDoc, defaults: PolicyDoc) => (diffFromDefaults(doc as never, defaults as never) as PolicyDoc | undefined) ?? {};

/**
 * Repository settings › Agents and policy. Edits the Repository's Autonomy Policy as a form or as TOML text
 * (validated before saving), saves with If-Match so concurrent edits are refused, and shows the explainer and the
 * denial feed. The form saves only what differs from the defaults.
 */
export function SettingsPolicy({ owner, repo }: { owner: string; repo: string }) {
  const enc = `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/policy`;
  const [rev, setRev] = useState(0);
  const r = useApiGet<PolicyResponse>(`${enc}?v=${rev}`);
  const [view, setView] = useState<"form" | "toml">("form");
  const [doc, setDoc] = useState<PolicyDoc>({});
  const [text, setText] = useState("");
  const [saving, setSaving] = useState(false);
  const [conflict, setConflict] = useState(false);
  useEffect(() => {
    if (!r.data) return;
    setDoc(r.data.effective);
    setText(toToml(JSON.parse(r.data.document || "{}") as PolicyDoc));
    setConflict(false);
  }, [r.data]);
  if (r.loading) return <p className="sub" role="status">Loading…</p>;
  if (!r.data) return <EmptyState title="No access" hint={r.error?.message ?? "You need admin access to manage the Autonomy Policy."} />;
  const data = r.data;

  let tomlErr = "";
  let parsed: PolicyDoc | null = null;
  if (view === "toml") {
    try { parsed = fromToml(text); tomlErr = validatePolicy(parsed); } catch (e) { tomlErr = (e as Error).message; }
  }
  const switchView = (v: "form" | "toml") => {
    if (v === view) return;
    if (v === "toml") setText(toToml(overrides(doc, data.defaults)));
    else if (parsed && !tomlErr) setDoc({ ...data.defaults, ...parsed });
    setView(v);
  };
  const save = async () => {
    const body = view === "toml" ? parsed : overrides(doc, data.defaults);
    if (!body || tomlErr) return;
    setSaving(true);
    try {
      await api("PUT", enc, body, { "If-Match": String(data.version) });
      toast("Policy saved");
      setRev((n) => n + 1);
    } catch (e) {
      if (e instanceof ApiError && e.status === 412) setConflict(true); else toast(errorText(e));
    } finally { setSaving(false); }
  };
  const stored = data.document !== "{}" && data.document !== "";
  return (
    <>
      <h2 className="h1" style={{ fontSize: 17 }}>Agents and policy</h2>
      {!stored && <p className="sub">No Autonomy Policy. Agents follow the instance default policy.</p>}
      {conflict && <p role="alert" style={{ color: "var(--destructive)" }}>The policy changed since you opened it. <Button sm onClick={() => setRev((n) => n + 1)}>Reload</Button></p>}
      <Box title="Autonomy Policy" right={<span className="row">
        <Button sm variant={view === "form" ? "pri" : "default"} onClick={() => switchView("form")}>Form</Button>
        <Button sm variant={view === "toml" ? "pri" : "default"} onClick={() => switchView("toml")}>TOML</Button>
      </span>}>
        <div className="px-3 pb-3">
          {view === "form" ? <PolicyForm value={doc} onChange={setDoc} /> : <PolicyTomlEditor text={text} error={tomlErr} onChange={setText} />}
          <div className="mt-3"><Button variant="pri" disabled={saving || (view === "toml" && !!tomlErr)} onClick={save}>Save policy</Button></div>
        </div>
      </Box>
      <PolicyExplainer owner={owner} repo={repo} />
      <PolicyDenialFeed owner={owner} repo={repo} rev={rev} />
    </>
  );
}
