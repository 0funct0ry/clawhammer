import { greeting } from "../lib/greeting";
import { useUser } from "../lib/session";
import { AssignedIssues } from "../parts/AssignedIssues";
import { MyPulls } from "../parts/MyPulls";

/** Home: greeting, your open Pull Requests and the Issues assigned to you, both from the search API. Agent and Run panels arrive with their back ends. */
export function Home() {
  const user = useUser();
  const g = greeting();
  return (
    <div className="page">
      <h1 className="h1">{g.hello}, {user?.display_name.split(" ")[0] ?? "there"}</h1>
      <p className="sub">{g.date}. Your open Pull Requests and assigned Issues are below.</p>
      <div className="grid2" style={{ marginTop: 18 }}>
        <MyPulls title="My PRs" />
        <AssignedIssues title="Assigned to you" />
      </div>
    </div>
  );
}
