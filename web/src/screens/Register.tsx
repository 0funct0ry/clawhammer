import { useState } from "react";
import { Button } from "../components/ui/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/ui/Input";
import { Field } from "../components/ui/Field";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setSession, type User } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { AuthCard } from "../shell/AuthCard";

/** Registration (`/register`, optionally `?invite=<token>` from an admin's invite link): username, email, password. The server enforces auth.registration. */
export function Register() {
  const navigate = useNavigate();
  const invite = new URLSearchParams(window.location.search).get("invite") ?? "";
  const [f, setF] = useState({ username: "", email: "", password: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement>) => setF({ ...f, [k]: e.target.value });
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setErr("");
    try {
      setSession(await api<{ user: User; csrf: string }>("POST", "/auth/register", { ...f, invite }));
      navigate("/", { replace: true });
    } catch (x) { setErr(errorText(x)); } finally { setBusy(false); }
  };
  return (
    <AuthCard title="Create your account" subtitle={invite ? "You were invited to join this instance." : "Choose a username, it becomes your personal account."} onSubmit={submit}
      footer={<>Already have an account? <Link to="/sign-in">Sign in</Link></>}>
      <Field label="Username"><Input value={f.username} onChange={set("username")} autoComplete="username" required /></Field>
      <Field label="Email"><Input type="email" value={f.email} onChange={set("email")} autoComplete="email" required /></Field>
      <Field label="Password"><Input type="password" value={f.password} onChange={set("password")} autoComplete="new-password" required /></Field>
      <FormError message={err} />
      <Button className="w-full" type="submit" disabled={busy}>Create account</Button>
    </AuthCard>
  );
}
