import { useState } from "react";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

/** Password change for the signed-in user (PUT /user/password). Needs the current password; other sessions are signed out by the server. */
export function ChangePasswordForm() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [again, setAgain] = useState("");
  const [err, setErr] = useState("");
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    if (next !== again) { setErr("The new passwords do not match"); return; }
    setErr("");
    try {
      await api("PUT", "/user/password", { current, new: next });
      setCurrent(""); setNext(""); setAgain("");
      toast("Password changed");
    } catch (x) { setErr(errorText(x)); }
  };
  return (
    <form className="form" onSubmit={save} style={{ maxWidth: 420 }}>
      <div className="field"><label htmlFor="cp-c">Current password</label><Input id="cp-c" type="password" value={current} onChange={(e) => setCurrent(e.target.value)} autoComplete="current-password" required /></div>
      <div className="field"><label htmlFor="cp-n">New password</label><Input id="cp-n" type="password" value={next} onChange={(e) => setNext(e.target.value)} autoComplete="new-password" required /></div>
      <div className="field"><label htmlFor="cp-a">Repeat new password</label><Input id="cp-a" type="password" value={again} onChange={(e) => setAgain(e.target.value)} autoComplete="new-password" required /></div>
      <FormError message={err} />
      <div><Button variant="pri" type="submit">Change password</Button></div>
    </form>
  );
}
