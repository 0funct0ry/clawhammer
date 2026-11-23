import { render, screen, waitFor } from "@testing-library/react";
import { mockFetch } from "./test-utils/mockFetch";
import { App } from "./App";
import { Router } from "./router/Router";
import { setShowAgents } from "./lib/agentFeatures";
import { signInAs } from "./test-utils/session";

const b = "/acme/demo";
// [path, text the screen shows with no data behind it: a real empty state or a static layout]
const pages: [string, string][] = [
  ["/", "Activity"], ["/setup", "Set up clawhammer"], ["/sign-in", "Sign in"],
  ["/issues", "Assigned to you"], ["/pulls", "Review requested"], ["/milestones", "Milestones"], ["/explore/repos", "Explore"], ["/explore/users", "Explore"], ["/new/repo", "Create a new Repository"], ["/new/org", "Create a new Organization"], ["/new/migrate", "Migrate a Repository"], ["/runs", "No Runs yet"], [`${b}/runs`, "No Runs yet"], [`${b}/runs/318`, "No Runs yet"],
  [`${b}/releases`, "No Releases yet"], [`${b}/settings`, "Danger zone"], [`${b}/settings/access`, "Deploy keys"],
  [`${b}/settings/protection`, "Protection rules"], [`${b}/settings/pipelines`, "No Secrets or Variables yet"], [`${b}/settings/mirrors`, "No Mirrors yet"],
  [`${b}/settings/webhooks`, "No Webhooks yet"], ["/admin", "Site administration"], ["/admin/organizations", "Nothing to show yet"],
  ["/admin/runners", "Nothing to show yet"], ["/admin/storage", "Nothing to show yet"],
];
const agentPages: [string, string][] = [
  [`${b}/settings/agents`, "No Autonomy Policy"], ["/agents", "No Agents yet"], ["/leases", "No Leases held"], [`${b}/leases`, "No Leases held"], ["/acme/-/agents/scout", "No such Agent"],
];

function visit(p: string) {
  window.history.pushState(null, "", p);
  return render(<Router><App /></Router>);
}

beforeEach(() => { signInAs(); mockFetch({}); });

describe("with agent features on (dev)", () => {
  it.each([...pages, ...agentPages])("%s shows %s", async (p, text) => {
    setShowAgents(true);
    const { unmount } = visit(p);
    await waitFor(() => expect(document.body.textContent).toContain(text));
    unmount();
  });
});

describe("with agent features off", () => {
  it.each(agentPages)("%s is absent (404)", (p) => {
    setShowAgents(false);
    const { unmount } = visit(p);
    expect(screen.getByText("Page not found")).toBeInTheDocument();
    expect(screen.getByText(/absent rather than disabled/)).toBeInTheDocument();
    unmount();
    setShowAgents(true);
  });

  it("hides agent surfaces on shared pages", () => {
    setShowAgents(false);
    const r = visit("/");
    expect(screen.queryByRole("link", { name: "Agents" })).toBeNull();
    r.unmount();
    setShowAgents(true);
  });
});

it("unknown paths show 404 inside the shell", () => {
  visit("/acme/demo/nothing/at/all");
  expect(screen.getByText("Page not found")).toBeInTheDocument();
  expect(screen.getByRole("navigation", { name: "Primary" })).toBeInTheDocument();
});

describe("real data screens", () => {
  it("/daniel renders the signed-in user's real profile", async () => {
    mockFetch({ "GET /api/v1/owners/daniel": { body: { kind: "user", slug: "daniel", display_name: "Daniel Brooks" } }, "GET /api/v1/users/daniel": { body: { user: { id: "1", username: "daniel", display_name: "Daniel Brooks", is_site_admin: true, created_at: "" } } } });
    visit("/daniel");
    expect(await screen.findByText("Daniel Brooks")).toBeInTheDocument();
    expect(screen.getByText("No Repositories yet")).toBeInTheDocument();
  });

  it("/admin/users lists real users, /admin/invites lists invites, /settings shows the form", async () => {
    mockFetch({
      "GET /api/v1/admin/users": { body: { items: [{ id: "1", username: "sarah", display_name: "Sarah Mitchell", email: "s@x.io", is_site_admin: false, created_at: "" }] } },
      "GET /api/v1/admin/invites": { body: { items: [] } },
    });
    const a = visit("/admin/users");
    expect(await screen.findByText("Sarah Mitchell")).toBeInTheDocument();
    a.unmount();
    const b2 = visit("/admin/invites");
    expect(await screen.findByText("No invites yet")).toBeInTheDocument();
    b2.unmount();
    visit("/settings");
    expect(screen.getByLabelText("Display name")).toHaveValue("Daniel Brooks");
  });
});

describe("no mock data on real pages", () => {
  it("an unknown Repository under any owner, even northwind, is the 404 page", async () => {
    mockFetch({ "GET /api/v1/repos/northwind/atlas-api": { status: 404, body: { title: "not found" } } });
    visit("/northwind/atlas-api");
    expect(await screen.findByText("Page not found")).toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/atlas-api\/|Core HTTP API/);
  });

  it("the shell shows no fake Repositories, counts or live dots", () => {
    visit("/");
    expect(document.body.textContent).not.toMatch(/northwind|atlas-api|orbit-web|embedded Runner/);
    expect(document.querySelector(".rail .n, .rail .live")).toBeNull();
  });
});
