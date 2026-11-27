import { useEffect, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api, ApiError } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Repo } from "../lib/repos";
import { useUser, type User } from "../lib/session";
import { ContributionHeatmap, type ContributionDay } from "../parts/ContributionHeatmap";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";
import { RepoRow } from "./RepoRow";

type Tab = "overview" | "repositories" | "activity" | "starred";
const TABS: [Tab, string][] = [["overview", "Overview"], ["repositories", "Repositories"], ["activity", "Activity"], ["starred", "Starred"]];

const get = <T,>(path: string, fallback: T, set: (v: T) => void, key: string) => {
  let live = true;
  api<Record<string, T>>("GET", path).then((r) => live && set(r[key] ?? fallback), () => live && set(fallback));
  return () => { live = false; };
};

/**
 * `/{username}`: a User's profile from GET /users/{user}. Left card: avatar, name, handle, joined date, and (on your own profile) your Organizations.
 * Tabs: Overview (pinned Repositories and the contribution heatmap), Repositories (all you may see; on your own profile each row has Pin/Unpin, max 6),
 * Activity (recent days from the heatmap data) and Starred. Unknown names show the 404 page.
 */
export function UserProfile({ username }: { username: string }) {
  const me = useUser();
  const [state, setState] = useState<{ user?: User; missing?: boolean; loading: boolean }>({ loading: true });
  const [tab, setTab] = useState<Tab>("overview");
  const [repos, setRepos] = useState<Repo[]>([]);
  const [pins, setPins] = useState<Repo[]>([]);
  const [starred, setStarred] = useState<Repo[]>([]);
  const [days, setDays] = useState<ContributionDay[]>([]);
  const [orgs, setOrgs] = useState<{ slug: string; display_name: string }[]>([]);
  const own = me?.username === username;
  const u = encodeURIComponent(username);
  useEffect(() => {
    let live = true;
    setState({ loading: true });
    api<{ user: User }>("GET", `/users/${u}`)
      .then((r) => live && setState({ user: r.user, loading: false }))
      .catch((e) => live && setState({ missing: e instanceof ApiError && e.status === 404, loading: false }));
    return () => { live = false; };
  }, [u]);
  useEffect(() => get<Repo[]>(`/repos?owner=${u}`, [], setRepos, "repos"), [u]);
  useEffect(() => get<Repo[]>(`/users/${u}/pins`, [], setPins, "repos"), [u]);
  useEffect(() => get<Repo[]>(`/users/${u}/starred`, [], setStarred, "repos"), [u]);
  useEffect(() => get<ContributionDay[]>(`/users/${u}/contributions`, [], setDays, "days"), [u]);
  useEffect(() => (own ? get<{ slug: string; display_name: string }[]>("/orgs", [], setOrgs, "orgs") : undefined), [own]);
  if (state.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!state.user) return state.missing ? <NotFound /> : <div className="page"><p className="sub">Could not load this profile.</p></div>;
  const usr = state.user;
  const pinned = new Set(pins.map((r) => r.id));
  const togglePin = async (r: Repo) => {
    try {
      await api(pinned.has(r.id) ? "DELETE" : "PUT", `/user/pins/${r.owner}/${r.name}`);
      setPins(pinned.has(r.id) ? pins.filter((p) => p.id !== r.id) : [...pins, r]);
    } catch (e) { toast(errorText(e)); }
  };
  const list = (rs: Repo[], empty: string, pin = false) => rs.length === 0
    ? <EmptyState title={empty} hint={own ? "Use New Repository in the top bar to create one." : `${usr.display_name} has nothing to show here.`} />
    : <div className="list">{rs.map((r) => (
      <div key={r.id} className="flex items-center"><div className="min-w-0 flex-1"><RepoRow repo={r} /></div>
        {pin && own && <Button sm className="mr-3" aria-label={`${pinned.has(r.id) ? "Unpin" : "Pin"} ${r.name}`} onClick={() => togglePin(r)}>{pinned.has(r.id) ? "Unpin" : "Pin"}</Button>}</div>
    ))}</div>;
  const recent = [...days].reverse().slice(0, 30);
  return (
    <div className="page">
      <div className="grid gap-6 md:grid-cols-[260px_1fr]">
        <aside className="flex flex-col gap-2">
          <Avatar who={usr.username} name={usr.display_name} size={96} />
          <h1 className="h1">{usr.display_name}</h1>
          <p className="sub">@{usr.username}</p>
          {usr.bio && <p>{usr.bio}</p>}
          {usr.location && <p className="hint">{usr.location}</p>}
          {usr.website && <p className="hint"><a href={usr.website} rel="nofollow noopener">{usr.website}</a></p>}
          {usr.created_at && <p className="hint">Joined {new Date(usr.created_at).toLocaleDateString()}</p>}
          {own && <p className="hint"><Link to="/settings">Edit your profile</Link></p>}
          {orgs.length > 0 && <section><h5>Organizations</h5><ul>{orgs.map((o) => <li key={o.slug}><Link to={`/${o.slug}`}>{o.display_name || o.slug}</Link></li>)}</ul></section>}
        </aside>
        <div className="min-w-0">
          <nav aria-label="Profile" className="mb-4 flex gap-1 border-b border-border">
            {TABS.map(([id, label]) => (
              <button key={id} type="button" aria-current={tab === id ? "page" : undefined} onClick={() => setTab(id)}
                className={`border-b-2 px-3 py-2 text-[13px] ${tab === id ? "border-primary font-medium" : "border-transparent text-muted-foreground hover:text-foreground"}`}>{label}</button>
            ))}
          </nav>
          {tab === "overview" && <div className="flex flex-col gap-4">
            <Box title="Pinned" right={pins.length}>{list(pins, "Nothing pinned yet")}</Box>
            <Box title="Contributions"><div className="p-3"><ContributionHeatmap days={days} /></div></Box>
          </div>}
          {tab === "repositories" && <Box title="Repositories" right={repos.length}>{list(repos, "No Repositories yet", true)}</Box>}
          {tab === "activity" && <Box title="Recent activity">{recent.length === 0 ? <EmptyState title="No activity yet" hint="Issues, Pull Requests and reviews appear here." /> : (
            <div className="list">{recent.map((d) => <div key={d.date}><b>{d.date}</b> <span className="hint">{d.Issues} Issues · {d.Pulls} Pull Requests · {d.Reviews} reviews</span></div>)}</div>)}</Box>}
          {tab === "starred" && <Box title="Starred" right={starred.length}>{list(starred, "No starred Repositories")}</Box>}
        </div>
      </div>
    </div>
  );
}
