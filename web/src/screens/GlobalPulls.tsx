import { GlobalList } from "../parts/GlobalList";

/** Pull Requests across every Repository you can read (/pulls): filters Review requested, Created, Assigned, Reviewed by you, Mentioning, plus Open/Closed, search and Sort over GET /search/pulls. */
export function GlobalPulls() {
  return <GlobalList kind="pulls" initial="created" filters={[
    { id: "review", label: "Review requested", token: "review-requested:@me" },
    { id: "created", label: "Created by you", token: "author:@me" },
    { id: "assigned", label: "Assigned to you", token: "assignee:@me" },
    { id: "reviewed", label: "Reviewed by you", token: "reviewed-by:@me" },
    { id: "mentioned", label: "Mentioning you", token: "mentions:@me" },
  ]} />;
}
