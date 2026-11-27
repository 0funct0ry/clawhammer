import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { useApiGet } from "../lib/useApiGet";
import { Link } from "../router/Link";

/** Settings › Organizations: the Organizations you belong to, each linking to its page. */
export function SettingsOrgs() {
  const r = useApiGet<{ orgs: { slug: string; display_name: string }[] }>("/orgs");
  const orgs = r.data?.orgs ?? [];
  return (
    <Box title="Your Organizations" right={orgs.length}>
      {r.data && orgs.length === 0 ? <EmptyState title="You are not in any Organization" hint="Create one from New Organization in the top bar." />
        : <div className="list">{orgs.map((o) => <div key={o.slug}><Link to={`/${o.slug}`}>{o.display_name || o.slug}</Link></div>)}</div>}
    </Box>
  );
}
