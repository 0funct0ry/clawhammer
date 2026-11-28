import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { Router } from "../router/Router";
import { setShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "./RepoHead";
import { Ev } from "./Ev";
import { Comment } from "./Comment";
import { PlanCard } from "./PlanCard";

const repoDoc = (visibility: string, counts: object) => ({ repo: { id: "r", owner: "acme", name: "demo", description: "Demo repo", visibility, default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "" }, clone: { http: "" }, counts });

describe("RepoHead", () => {
  it("shows the real visibility and open counts, omitting zeros, and hides Leases when agents are off", async () => {
    setShowAgents(false);
    mockFetch({ "GET /api/v1/repos/acme/demo": { body: repoDoc("public", { open_issues: 3, open_pulls: 1, releases: 0 }) } });
    render(<Router><RepoHead owner="acme" repo="demo" tab="issues" /></Router>);
    expect(await screen.findByText("public")).toHaveAttribute("data-variant", "outline");
    expect(screen.getByRole("tab", { name: /Issues/ })).toHaveTextContent("Issues3");
    expect(screen.getByRole("tab", { name: /Pull Requests/ })).toHaveTextContent("Pull Requests1");
    expect(screen.getByRole("tab", { name: /Releases/ })).toHaveTextContent(/^Releases$/);
    expect(screen.getByRole("tab", { name: /Activity/ })).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: /Issues/ })).toHaveAttribute("aria-selected", "true");
    expect(screen.queryByRole("tab", { name: /Leases/ })).toBeNull();
    expect(screen.queryByText("private")).toBeNull();
    setShowAgents(true);
  });

  it("shows topics, website, Watch/Star counts and a Fork button when the server sends social data", async () => {
    const doc = repoDoc("public", { open_issues: 0, open_pulls: 0, releases: 0 }) as { social?: object };
    doc.social = { topics: ["go", "git"], website: "https://demo.dev", stars: 12, watchers: 4, forks: 1, starred: false, watching: "" };
    mockFetch({ "GET /api/v1/repos/acme/demo": { body: doc } });
    render(<Router><RepoHead owner="acme" repo="demo" tab="code" /></Router>);
    expect(await screen.findByText("go")).toBeInTheDocument();
    expect(screen.getByText("demo.dev")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Fork/ })).toBeInTheDocument();
    expect(screen.getByText("12")).toBeInTheDocument();
  });

  it("omits every count when they are zero", async () => {
    mockFetch({ "GET /api/v1/repos/acme/demo": { body: repoDoc("private", { open_issues: 0, open_pulls: 0, releases: 0 }) } });
    render(<Router><RepoHead owner="acme" repo="demo" tab="code" /></Router>);
    expect(await screen.findByText("private")).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: /Issues/ })).toHaveTextContent(/^Issues$/);
  });
});

it("Ev and Comment render mockup structure", () => {
  const { container } = render(<><Ev icon="👤">assigned</Ev><Comment head="Tom">body</Comment></>);
  expect(container.querySelector(".ev .ic")).toHaveTextContent("👤");
  expect(container.querySelector(".comment .bd")).toHaveTextContent("body");
});

it("PlanCard lists files with change kinds", () => {
  const { container } = render(<PlanCard />);
  expect(container.querySelectorAll(".chg")).toHaveLength(3);
  expect(screen.getByText("Approved by Daniel Brooks")).toBeInTheDocument();
});
