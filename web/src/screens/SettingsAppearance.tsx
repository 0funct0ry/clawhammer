import { useState } from "react";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { FormRow } from "../components/ui/FormRow";
import { Segmented } from "../components/ui/Segmented";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setUser, type User } from "../lib/session";
import { applyTheme } from "../lib/theme";

/** Settings › Appearance: theme (system, light, dark), editor tab size and default diff view. Stored on your account (PUT /user/preferences), so they follow you to other browsers; every change saves at once. */
export function SettingsAppearance({ user }: { user: User }) {
  const [theme, setTheme] = useState(user.theme ?? "system");
  const [tab, setTab] = useState(String(user.tab_size ?? 4));
  const [diff, setDiff] = useState(user.diff_view ?? "unified");
  const [err, setErr] = useState("");
  const save = async (t: string, ts: string, d: string) => {
    setErr("");
    try {
      await api("PUT", "/user/preferences", { theme: t, tab_size: Number(ts), diff_view: d });
      setUser({ ...user, theme: t as User["theme"], tab_size: Number(ts), diff_view: d as User["diff_view"] });
      toast("Preferences saved");
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <FormError message={err} />
      <FormRow label="Theme" help="System follows your operating system.">
        <Segmented label="Theme" value={theme} onChange={(v) => { setTheme(v as typeof theme); applyTheme(v as typeof theme); void save(v, tab, diff); }} options={[{ value: "system", label: "System" }, { value: "light", label: "Light" }, { value: "dark", label: "Dark" }]} />
      </FormRow>
      <FormRow label="Tab size" help="Used by the code editor and the code browser.">
        <Segmented label="Tab size" value={tab} onChange={(v) => { setTab(v); void save(theme, v, diff); }} options={["2", "4", "8"].map((v) => ({ value: v, label: v }))} />
      </FormRow>
      <FormRow label="Diff view" help="How diffs open by default.">
        <Segmented label="Diff view" value={diff} onChange={(v) => { setDiff(v as typeof diff); void save(theme, tab, v); }} options={[{ value: "unified", label: "Unified" }, { value: "split", label: "Split" }]} />
      </FormRow>
    </div>
  );
}
