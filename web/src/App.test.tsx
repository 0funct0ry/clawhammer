import { render, screen, waitFor } from "@testing-library/react";
import { mockFetch } from "./test-utils/mockFetch";
import { App } from "./App";
import { Router } from "./router/Router";
import { setShowAgents } from "./lib/agentFeatures";
import { signInAs } from "./test-utils/session";

const b = "/northwind/atlas-api";
// [path, text the mockup shows on that view]
const pages: [string, string][] = [
  ["/", "Review queue"], ["/setup", "Set up clawhammer"], ["/sign-in", "Sign in"], ["/northwind", "Repositories"],
  [b, "README.md"], [`${b}/tree/cmd`, "README.md"], [`${b}/blob/internal/retry/backoff.go`, "26 lines, 612 B, Go"],
  [`${b}/commits`, "History of main"], [`${b}/commit/a91f0c2`, "Merge #54: tidy worker shutdown"], [`${b}/branches`, "Ahead / behind main"],
  ["/issues", "j / k to move, o to open"], [`${b}/issues`, "14 open"], [`${b}/issues/42`, "Retry backoff makes one attempt fewer than max_attempts"],
  ["/pulls", "131 merged"], [`${b}/pulls`, "131 merged"], [`${b}/pulls/57`, "Squash and merge"], [`${b}/pulls/57/commits`, "Add failing table test for Backoff attempts"],
  [`${b}/pulls/57/checks`, "ci / test (go 1.22)"], [`${b}/pulls/57/files`, "3 files changed, +31 −3"],
  ["/runs", "All Runs"], [`${b}/runs`, "All Runs"], [`${b}/runs/318`, "Re-run failed Jobs"], [`${b}/runs/318/jobs/test-1.22`, "undefined: slices.Repeat"],
  [`${b}/releases`, "atlas-api_0.9.0_linux_amd64.tar.gz"], [`${b}/settings`, "Danger zone"], [`${b}/settings/access`, "Deploy keys"],
  [`${b}/settings/protection`, "Protection rules"], [`${b}/settings/pipelines`, "DEPLOY_TOKEN"], [`${b}/settings/mirrors`, "No Mirrors yet"],
  [`${b}/settings/webhooks`, "Webhooks"], ["/admin", "Site administration"], ["/admin/organizations", "northwind"],
  ["/admin/runners", "mac-mini-01"], ["/admin/mirrors", "auth failed: token expired"], ["/admin/tasks", "mirror.sync"], ["/admin/storage", "orbit-web"], ["/admin/settings", "Registration"],
];
const agentPages: [string, string][] = [
  [`${b}/pulls/57/trajectory`, "Expand all"], [`${b}/settings/agents`, "Autonomy Policy"], ["/agents", "Every Agent has a human Sponsor"],
  ["/leases", "Updates live."], [`${b}/leases`, "Updates live."], ["/northwind/-/agents/scout", "Runaway guard"],
];

function visit(p: string) {
  window.history.pushState(null, "", p);
  return render(<Router><App /></Router>);
}

beforeEach(() => { signInAs(); mockFetch({}); });

describe("with agent features on (mockup default)", () => {
  it.each([...pages, ...agentPages])("%s shows %s", async (p, text) => {
    setShowAgents(true);
    const { unmount } = visit(p);
    // The Repository home first asks the API whether this is a real Repository, then falls back to the mock page.
    await waitFor(() => expect(document.body.textContent).toContain(text));
    unmount();
  });
});

describe("with agent features off", () => {
  it.each(agentPages)("%s is absent (404)", (p) => {
    setShowAgents(false);
    const { unmount } = visit(p);
    expect(screen.getByText("404")).toBeInTheDocument();
    expect(screen.getByText(/absent rather than disabled/)).toBeInTheDocument();
    unmount();
    setShowAgents(true);
  });

  it("hides agent surfaces on shared pages", () => {
    setShowAgents(false);
    const { unmount } = visit(`${b}/issues/42`);
    expect(screen.queryByLabelText("Plan")).toBeNull();
    expect(screen.queryByText("Break Lease")).toBeNull();
    unmount();
    const r2 = visit("/");
    expect(screen.queryByText("Agent activity")).toBeNull();
    expect(screen.queryByText("Plans awaiting your decision")).toBeNull();
    r2.unmount();
    setShowAgents(true);
  });
});

it("unknown paths show 404 inside the shell", () => {
  visit("/northwind/atlas-api/nothing/at/all");
  expect(screen.getByText("404")).toBeInTheDocument();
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
