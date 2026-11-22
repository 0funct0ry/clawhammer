import { useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { errorText } from "../lib/errorText";
import { signIn, useSession } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { AuthCard } from "../shell/AuthCard";

/** Standalone sign-in by username or email. Shows the server's error (bad credentials, lockout with wait time); links to registration when it is open. */
export function SignIn() {
  const navigate = useNavigate();
  const { registration } = useSession();
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setErr("");
    try { await signIn(login, password); navigate("/", { replace: true }); }
    catch (x) { setErr(errorText(x)); } finally { setBusy(false); }
  };
  return (
    <AuthCard title="Sign in" subtitle="Welcome back. Use your username or email." onSubmit={submit}
      footer={registration === "open" ? <>New here? <Link to="/register">Create an account</Link></> : undefined}>
      <div className="field"><label htmlFor="si-u">Username or email</label><Input id="si-u" value={login} onChange={(e) => setLogin(e.target.value)} autoComplete="username" autoFocus required /></div>
      <div className="field"><label htmlFor="si-p">Password</label><Input id="si-p" type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required /></div>
      <FormError message={err} />
      <Button variant="pri" className="block" type="submit" disabled={busy}>Sign in</Button>
    </AuthCard>
  );
}
