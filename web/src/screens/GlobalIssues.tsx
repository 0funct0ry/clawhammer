import { GlobalList } from "../parts/GlobalList";

/** Issues across every Repository you can read (/issues): left filter menu (Assigned, Created, Mentioning, In your repositories), Open/Closed, search and Sort over GET /search/issues. */
export function GlobalIssues() {
  return <GlobalList kind="issues" initial="assigned" filters={[
    { id: "assigned", label: "Assigned to you", token: "assignee:@me" },
    { id: "created", label: "Created by you", token: "author:@me" },
    { id: "mentioned", label: "Mentioning you", token: "mentions:@me" },
    { id: "all", label: "In your repositories", token: "" },
  ]} />;
}
