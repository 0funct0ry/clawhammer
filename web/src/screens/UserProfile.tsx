import { useEffect, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { Avatar as OrgAvatar } from "../components/ui/Avatar";
import { EmptyState as IconEmptyState } from "../components/ui/EmptyState";
import { Badge } from "../components/ui/Badge";
import { Button as UiButton } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { Separator } from "../components/ui/Separator";
import { Tabs } from "../components/ui/Tabs";
import { Icon } from "../icons/Icon";
import { useNavigate } from "../router/hooks";
import { toast } from "../components/toastBus";
import { api, ApiError } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Repo } from "../lib/repos";
import { useUser, type User } from "../lib/session";
import { ContributionHeatmap, contributionTotal, type ContributionDay } from "../parts/ContributionHeatmap";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";
import { RepoRow } from "./RepoRow";

type Tab = "overview" | "repositories" | "activity" | "starred";
const joined = (iso: string) => new Date(iso).toLocaleDateString(undefined, { month: "long", year: "numeric" });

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
  const nav = useNavigate();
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
  const kv = (icon: "org" | "map" | "mail" | "cal" | "globe", body: React.ReactNode) => <div className="my-1.5 flex items-center gap-2 text-muted-foreground"><Icon name={icon} size={14} className="text-subtle" />{body}</div>;
  const tabs = [
    { id: "overview", label: "Overview", icon: "book" as const },
    { id: "repositories", label: "Repositories", icon: "repo" as const, count: repos.length },
    { id: "activity", label: "Activity", icon: "activity" as const },
    { id: "starred", label: "Starred", icon: "star" as const, count: starred.length },
  ];
  return (
    <div className="page">
      <section className="gridband bleed border-b border-border bg-card"><div className="h-24" /></section>
      <div className="grid gap-8 md:grid-cols-[280px_minmax(0,1fr)] md:items-start">
        <aside>
          <div className="relative z-10 -mt-[76px] inline-flex rounded-full ring-4 ring-background"><Avatar who={usr.username} name={usr.display_name} size={112} /></div>
          <h1 className="m-0 mt-3 text-2xl font-bold tracking-tight">{usr.display_name}</h1>
          <div className="text-base text-muted-foreground">@{usr.username}</div>
          {usr.bio && <p className="my-3">{usr.bio}</p>}
          {own && <UiButton variant="outline" className="mb-3 w-full" onClick={() => nav("/settings")}>Edit profile</UiButton>}
          {usr.location && kv("map", usr.location)}
          {own && usr.email && kv("mail", usr.email)}
          {usr.website && kv("globe", <a href={usr.website} rel="nofollow noopener">{usr.website}</a>)}
          {usr.created_at && kv("cal", `Joined ${joined(usr.created_at)}`)}
          {orgs.length > 0 && <><Separator className="my-4" /><h5 className="mb-2 text-xs font-bold uppercase tracking-wider text-muted-foreground">Organizations</h5>
            <div className="flex flex-wrap gap-1.5">{orgs.map((o) => <Link key={o.slug} to={`/${o.slug}`} aria-label={o.display_name || o.slug}><OrgAvatar name={o.display_name || o.slug} kind="org" size="lg" /></Link>)}</div></>}
        </aside>
        <div className="min-w-0">
          <div className="mb-4"><Tabs tabs={tabs} value={tab} onChange={(id) => setTab(id as Tab)} label="Profile" /></div>
          {tab === "overview" && <div className="flex flex-col gap-4">
            <h3 className="m-0 text-base font-bold">Pinned</h3>
            {pins.length === 0 ? <Card><IconEmptyState icon="repo" title="Nothing pinned yet" /></Card> : <div className="grid gap-3 sm:grid-cols-2">{pins.map((r) => (
              <Card key={r.id} className="px-4 py-3.5">
                <div className="flex items-center gap-2"><Icon name="repo" size={14} className="text-subtle" /><Link to={`/${r.owner}/${r.name}`} className="font-bold">{r.name}</Link><Badge variant="outline" className="capitalize">{r.visibility}</Badge></div>
                {r.description && <p className="my-2 text-[13px] text-muted-foreground">{r.description}</p>}
              </Card>))}</div>}
            <Card><CardHeader><CardTitle>{contributionTotal(days).toLocaleString()} contributions in the last year</CardTitle></CardHeader><CardContent><ContributionHeatmap days={days} /></CardContent></Card>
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
