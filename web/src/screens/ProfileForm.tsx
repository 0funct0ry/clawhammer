import { useRef, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Button } from "../components/Button";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { FormRow } from "../components/ui/FormRow";
import { Input } from "../components/ui/Input";
import { Textarea } from "../components/ui/Textarea";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { setUser, type User } from "../lib/session";

/**
 * Settings › Public profile: display name, website, location and bio (PATCH /user/profile) plus avatar upload
 * (PUT /user/avatar, PNG/JPEG/GIF up to 512 KB) and removal. The username and email live under Account.
 */
export function ProfileForm({ user }: { user: User }) {
  const [displayName, setDisplayName] = useState(user.display_name);
  const [website, setWebsite] = useState(user.website ?? "");
  const [location, setLocation] = useState(user.location ?? "");
  const [bio, setBio] = useState(user.bio ?? "");
  const [err, setErr] = useState("");
  const [rev, setRev] = useState(0);
  const file = useRef<HTMLInputElement>(null);
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      const r = await api<{ user: User }>("PATCH", "/user/profile", { display_name: displayName, website, location, bio });
      setUser({ ...user, ...r.user });
      toast("Profile saved");
    } catch (x) { setErr(errorText(x)); }
  };
  const upload = async (f: File) => {
    setErr("");
    try {
      await api("PUT", "/user/avatar", f);
      setRev((n) => n + 1);
      toast("Avatar updated");
    } catch (x) { setErr(errorText(x)); }
  };
  return (
    <form onSubmit={save}>
      <FormRow label="Avatar" help="PNG, JPEG or GIF, up to 512 KB.">
        <div className="flex items-center gap-3">
          <Avatar who={user.username} name={user.display_name} size={64} />
          <input ref={file} type="file" accept="image/png,image/jpeg,image/gif" aria-label="Upload avatar" className="hidden" onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])} />
          <Button type="button" onClick={() => file.current?.click()}>Upload</Button>
          <Button type="button" onClick={() => api("DELETE", "/user/avatar").then(() => { setRev((n) => n + 1); toast("Avatar removed"); }, (x) => setErr(errorText(x)))}>Remove</Button>
          {rev > 0 && <img src={`/api/v1/avatars/${user.username}?v=${rev}`} alt="" className="size-8 rounded-full" />}
        </div>
      </FormRow>
      <FormRow label="Display name" htmlFor="pf-dn"><Input id="pf-dn" value={displayName} onChange={(e) => setDisplayName(e.target.value)} /></FormRow>
      <FormRow label="Website" htmlFor="pf-web"><Input id="pf-web" value={website} placeholder="https://" onChange={(e) => setWebsite(e.target.value)} /></FormRow>
      <FormRow label="Location" htmlFor="pf-loc"><Input id="pf-loc" value={location} onChange={(e) => setLocation(e.target.value)} /></FormRow>
      <FormRow label="Bio" help="Up to 500 characters." htmlFor="pf-bio"><Textarea id="pf-bio" rows={4} value={bio} onChange={(e) => setBio(e.target.value)} /></FormRow>
      <FormError message={err} />
      <div><Button variant="pri" type="submit">Save profile</Button></div>
    </form>
  );
}
