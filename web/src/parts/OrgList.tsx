import { Avatar } from "../components/ui/Avatar";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { CardAction } from "../components/ui/CardAction";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { Icon } from "../icons/Icon";
import { useMyOrgs } from "../lib/myOrgs";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";

/** Dashboard right column "Organizations": the Organizations you belong to, with a plus button to create one. Empty state when you are in none. */
export function OrgList() {
  const orgs = useMyOrgs();
  const navigate = useNavigate();
  return (
    <Card>
      <CardHeader><CardTitle>Organizations</CardTitle><CardAction><Button size="sm" variant="ghost" aria-label="New Organization" onClick={() => navigate("/new/org")}><Icon name="plus" size={13} /></Button></CardAction></CardHeader>
      <CardContent>
        {orgs.length === 0 && <p className="m-0 text-muted-foreground">You are not in any Organization yet.</p>}
        <ul className="m-0 grid list-none gap-2 p-0">
          {orgs.map((o) => <li key={o.id} className="flex items-center gap-2"><Avatar name={o.display_name || o.slug} kind="org" /><Link to={`/${o.slug}`}>{o.display_name || o.slug}</Link></li>)}
        </ul>
      </CardContent>
    </Card>
  );
}
