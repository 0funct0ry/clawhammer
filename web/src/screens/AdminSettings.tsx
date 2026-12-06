import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Select } from "../components/ui/Select";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useApiGet } from "../lib/useApiGet";

type Settings = { registration: string; org_creation: string; agents_enabled: boolean; restart_required: boolean };

const REGISTRATION = [{ value: "open", label: "Open: anyone can register" }, { value: "invite", label: "Invite only" }, { value: "closed", label: "Closed: administrators create Users" }];
const ORG_CREATION = [{ value: "everyone", label: "Every User" }, { value: "admins", label: "Site administrators only" }];
const AGENTS = [{ value: "off", label: "Off" }, { value: "on", label: "On" }];

/**
 * Admin › Site settings: who can register, who can create Organizations and the agents switch (GET/PUT /admin/settings). Registration and
 * Organization creation apply immediately; the agents switch is saved but takes effect at the next server start, which the
 * "restart required" notice says. Uses the custom Select, never a native control.
 */
export function AdminSettings() {
  const r = useApiGet<Settings>("/admin/settings");
  const [form, setForm] = useState<Settings | null>(null);
  const [err, setErr] = useState("");
  const [saved, setSaved] = useState(false);
  useEffect(() => { if (r.data) setForm(r.data); }, [r.data]);
  if (!form) return <Box title="Site settings"><FormError message={r.error ? errorText(r.error) : ""} /></Box>;
  const set = (k: keyof Settings, v: string | boolean) => { setSaved(false); setForm({ ...form, [k]: v }); };
  const save = async () => {
    setErr("");
    try {
      const next = await api<Settings>("PUT", "/admin/settings", { registration: form.registration, org_creation: form.org_creation, agents_enabled: form.agents_enabled });
      setForm(next); setSaved(true);
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Box title="Site settings">
      <div className="flex flex-col gap-4 p-3 text-[13px]">
        <div className="flex flex-col gap-1"><span>Registration</span><Select label="Registration" options={REGISTRATION} value={form.registration} onChange={(v) => set("registration", v)} /></div>
        <div className="flex flex-col gap-1"><span>Organization creation</span><Select label="Organization creation" options={ORG_CREATION} value={form.org_creation} onChange={(v) => set("org_creation", v)} /></div>
        <div className="flex flex-col gap-1"><span>Agent features</span><Select label="Agent features" options={AGENTS} value={form.agents_enabled ? "on" : "off"} onChange={(v) => set("agents_enabled", v === "on")} /></div>
        {form.restart_required && <p role="status" className="text-muted-foreground">Restart required: the agents switch takes effect when the server next starts.</p>}
        <FormError message={err} />
        <div className="flex items-center gap-3"><Button variant="pri" onClick={save}>Save settings</Button>{saved && <span role="status">Saved</span>}</div>
      </div>
    </Box>
  );
}
