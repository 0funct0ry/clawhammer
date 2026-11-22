import { useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setSession, type User } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { AuthCard } from "../shell/AuthCard";

/** First-run setup: creates the first site admin and the public URL via POST /setup, then signs that admin in. Shown only until setup completes. */
export function Setup() {
  const navigate = useNavigate();
  const [f, setF] = useState({ username: "", email: "", password: "", url: window.location.origin });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement>) => setF({ ...f, [k]: e.target.value });
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setErr("");
    try {
      setSession(await api<{ user: User; csrf: string }>("POST", "/setup", { username: f.username, email: f.email, password: f.password, public_url: f.url }));
      navigate("/", { replace: true });
    } catch (x) { setErr(errorText(x)); } finally { setBusy(false); }
  };
  return (
    <AuthCard title="Set up clawhammer" subtitle="Create the first administrator. This page disappears once setup is done." onSubmit={submit}>
      <div className="field"><label htmlFor="su-u">Username</label><Input id="su-u" value={f.username} onChange={set("username")} autoComplete="username" required /></div>
      <div className="field"><label htmlFor="su-e">Email</label><Input id="su-e" type="email" value={f.email} onChange={set("email")} autoComplete="email" required /></div>
      <div className="field"><label htmlFor="su-p">Password</label><Input id="su-p" type="password" value={f.password} onChange={set("password")} autoComplete="new-password" required /></div>
      <div className="field"><label htmlFor="su-url">Public URL</label><Input id="su-url" value={f.url} onChange={set("url")} /><p className="hint">Used in links and clone URLs.</p></div>
      <FormError message={err} />
      <Button variant="pri" className="block" type="submit" disabled={busy}>Finish setup</Button>
    </AuthCard>
  );
}
