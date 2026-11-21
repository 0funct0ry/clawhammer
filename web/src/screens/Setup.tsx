import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { Brand } from "../icons/Brand";
import { useNavigate } from "../router/hooks";

/** First-run setup (mock): first administrator and public URL. Real setup gating arrives in M2. */
export function Setup() {
  const navigate = useNavigate();
  return (
    <div className="auth">
      <form className="box form" onSubmit={(e) => { e.preventDefault(); navigate("/sign-in"); }}>
        <div className="brand" style={{ display: "flex", gap: 8, alignItems: "center", fontWeight: 700 }}><Brand />clawhammer</div>
        <div className="temper" />
        <h1 className="h1" style={{ fontSize: 18 }}>Set up clawhammer</h1>
        <p className="sub" style={{ margin: 0 }}>Create the first administrator. This page disappears once setup is done.</p>
        <div className="field"><label htmlFor="su-u">Username</label><Input id="su-u" /></div>
        <div className="field"><label htmlFor="su-e">Email</label><Input id="su-e" type="email" /></div>
        <div className="field"><label htmlFor="su-p">Password</label><Input id="su-p" type="password" /></div>
        <div className="field"><label htmlFor="su-url">Public URL</label><Input id="su-url" defaultValue="http://localhost:7420" /></div>
        <Button variant="pri" type="submit">Finish setup</Button>
      </form>
    </div>
  );
}
