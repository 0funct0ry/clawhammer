import { useState } from "react";
import { Button } from "../components/ui/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/ui/Input";
import { Field } from "../components/ui/Field";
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
    <AuthCard title="Set up clawhammer" badge="Step 1 of 1" subtitle="Create the first administrator. This page disappears once setup is done." onSubmit={submit}>
      <Field label="Username"><Input value={f.username} onChange={set("username")} autoComplete="username" required /></Field>
      <Field label="Email"><Input type="email" value={f.email} onChange={set("email")} autoComplete="email" required /></Field>
      <Field label="Password"><Input type="password" value={f.password} onChange={set("password")} autoComplete="new-password" required /></Field>
      <Field label="Public URL" help="Used in links and clone URLs."><Input value={f.url} onChange={set("url")} /></Field>
      <FormError message={err} />
      <Button className="w-full" type="submit" disabled={busy}>Finish setup</Button>
    </AuthCard>
  );
}
