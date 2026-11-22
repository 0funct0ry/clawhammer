import { useEffect, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { api, ApiError } from "../lib/api";
import type { Repo } from "../lib/repos";
import { useUser, type User } from "../lib/session";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";
import { RepoRow } from "./RepoRow";

/** `/{username}`: a real User's personal account page from GET /users/{user}: name, handle and their Repositories (only the ones you may see). Unknown names show the 404 page. */
export function UserProfile({ username }: { username: string }) {
  const me = useUser();
  const [state, setState] = useState<{ user?: User; missing?: boolean; loading: boolean }>({ loading: true });
  useEffect(() => {
    let live = true;
    setState({ loading: true });
    api<{ user: User }>("GET", `/users/${encodeURIComponent(username)}`)
      .then((r) => live && setState({ user: r.user, loading: false }))
      .catch((e) => live && setState({ missing: e instanceof ApiError && e.status === 404, loading: false }));
    return () => { live = false; };
  }, [username]);
  const [repos, setRepos] = useState<Repo[]>([]);
  useEffect(() => {
    let live = true;
    api<{ repos: Repo[] }>("GET", `/repos?owner=${encodeURIComponent(username)}`).then((r) => live && setRepos(r.repos), () => live && setRepos([]));
    return () => { live = false; };
  }, [username]);
  if (state.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!state.user) return state.missing ? <NotFound /> : <div className="page"><p className="sub">Could not load this profile.</p></div>;
  const u = state.user;
  return (
    <div className="page">
      <div className="row" style={{ gap: 12 }}>
        <Avatar who={u.username} name={u.display_name} size={40} />
        <div><h1 className="h1">{u.display_name}</h1><p className="sub">@{u.username}</p></div>
      </div>
      <div style={{ marginTop: 18 }}>
        <Box title="Repositories" right={repos.length}>
          {repos.length === 0
            ? <EmptyState title="No Repositories yet" hint={me?.username === u.username ? "Use New Repository in the top bar to create one." : `${u.display_name} has no public Repositories.`} />
            : <div className="list">{repos.map((r) => <RepoRow key={r.id} repo={r} />)}</div>}
        </Box>
        {me?.username === u.username && <p className="hint"><Link to="/settings">Edit your profile</Link></p>}
      </div>
    </div>
  );
}
