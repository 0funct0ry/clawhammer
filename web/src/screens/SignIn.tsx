import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { Brand } from "../icons/Brand";
import { useNavigate } from "../router/hooks";

/** Standalone sign-in (mock, in the mockup's box style). Submitting goes Home; real auth arrives in M2. */
export function SignIn() {
  const navigate = useNavigate();
  return (
    <div className="auth">
      <form className="box form" onSubmit={(e) => { e.preventDefault(); navigate("/"); }}>
        <div className="brand" style={{ display: "flex", gap: 8, alignItems: "center", fontWeight: 700 }}><Brand />clawhammer</div>
        <div className="temper" />
        <h1 className="h1" style={{ fontSize: 18 }}>Sign in</h1>
        <div className="field"><label htmlFor="si-u">Username or email</label><Input id="si-u" defaultValue="daniel" /></div>
        <div className="field"><label htmlFor="si-p">Password</label><Input id="si-p" type="password" defaultValue="password" /></div>
        <Button variant="pri" type="submit">Sign in</Button>
      </form>
    </div>
  );
}
