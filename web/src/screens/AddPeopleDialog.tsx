import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { RolePicker } from "../components/RolePicker";
import { UserPicker } from "../components/UserPicker";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Role } from "../lib/orgs";

/**
 * "Add people" dialog for Repository settings › Collaborators. Props: `base` (`/repos/{o}/{r}`), `orgOwned` (also offers a Team),
 * `exclude` (usernames already granted) and `onAdded`. Pick a username (or a Team on Organization Repositories) and a role, then Add.
 */
export function AddPeopleDialog({ open, base, orgOwned, exclude, onClose, onAdded }: { open: boolean; base: string; orgOwned: boolean; exclude: string[]; onClose: () => void; onAdded: (who: string) => void }) {
  const [user, setUser] = useState("");
  const [team, setTeam] = useState("");
  const [role, setRole] = useState<Role>("read");
  const [err, setErr] = useState("");
  const who = user || team;
  const add = async () => {
    setErr("");
    try {
      await api("PUT", user ? `${base}/collaborators/${user}` : `${base}/teams/${team}`, { role });
      setUser(""); setTeam(""); setRole("read");
      onAdded(who);
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title="Add people" onClose={onClose}
      footer={<><Button onClick={onClose}>Cancel</Button><Button variant="pri" disabled={!who} onClick={add}>Add</Button></>}>
      <div className="form">
        <p className="hint">Give a person, or a Team, access to this Repository.</p>
        <div className="field"><UserPicker label="Username" value={user} onChange={(v) => { setUser(v); if (v) setTeam(""); }} exclude={exclude} /></div>
        {orgOwned && <div className="field"><label htmlFor="ap-team">Team</label><Input id="ap-team" value={team} onChange={(e) => { setTeam(e.target.value); if (e.target.value) setUser(""); }} placeholder="team" /></div>}
        <div className="field"><label>Role</label><RolePicker value={role} onChange={setRole} label="Role to grant" /></div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
