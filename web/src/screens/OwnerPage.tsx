import { useEffect } from "react";
import { useApiGet } from "../lib/useApiGet";
import type { Owner } from "../lib/orgs";
import { useNavigate } from "../router/hooks";
import { NotFound } from "./NotFound";
import { OrgPage } from "./OrgPage";
import { UserProfile } from "./UserProfile";

/** `/{owner}`: resolves the slug with GET /owners/{slug} and shows a User profile or an Organization page. An old slug (after a rename) redirects to the current one; an unknown slug shows the 404 page. */
export function OwnerPage({ owner }: { owner: string }) {
  const navigate = useNavigate();
  const r = useApiGet<Owner>(`/owners/${encodeURIComponent(owner)}`);
  const to = r.data?.kind === "org" ? r.data.redirect_to : undefined;
  useEffect(() => { if (to) navigate(`/${to}`, { replace: true }); }, [to, navigate]);
  if (r.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!r.data) return r.error?.status === 404 ? <NotFound /> : <div className="page"><p className="sub">Could not load this page.</p></div>;
  return r.data.kind === "org" ? <OrgPage info={r.data} /> : <UserProfile username={owner} />;
}
