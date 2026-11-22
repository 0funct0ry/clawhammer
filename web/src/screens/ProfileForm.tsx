import { useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setUser, type User } from "../lib/session";

/** Profile editor for the signed-in user: display name and email, saved with PATCH /user. The username (your personal account's namespace) is read-only. */
export function ProfileForm({ user }: { user: User }) {
  const [displayName, setDisplayName] = useState(user.display_name);
  const [email, setEmail] = useState(user.email ?? "");
  const [err, setErr] = useState("");
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      const r = await api<{ user: User }>("PATCH", "/user", { display_name: displayName, email });
      setUser(r.user);
      toast("Profile saved");
    } catch (x) { setErr(errorText(x)); }
  };
  return (
    <form className="form" onSubmit={save} style={{ maxWidth: 420 }}>
      <div className="field"><label htmlFor="pf-un">Username</label><Input id="pf-un" value={user.username} disabled readOnly /></div>
      <div className="field"><label htmlFor="pf-dn">Display name</label><Input id="pf-dn" value={displayName} onChange={(e) => setDisplayName(e.target.value)} /></div>
      <div className="field"><label htmlFor="pf-em">Email</label><Input id="pf-em" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></div>
      <FormError message={err} />
      <div><Button variant="pri" type="submit">Save profile</Button></div>
    </form>
  );
}
