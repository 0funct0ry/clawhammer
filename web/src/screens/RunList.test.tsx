import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { RunList, runQuery } from "./RunList";
import { NO_FILTERS } from "../components/pipeline/RunFilters";

const run = (n: number, over = {}) => ({ id: `R${n}`, number: n, pipeline: "ci", pipeline_name: "CI", title: `Run ${n}`, trigger: "push", ref: "refs/heads/main", sha: "abc", status: "completed",
  conclusion: "success", approval: "none", created_at: "2026-01-01T00:00:00Z", owner: "o", repo: "r", ...over });
const page = (runs: unknown[], extra = {}) => ({ body: { runs, ...extra } });
const repoRoutes = { "GET /api/v1/repos/o/r/pipelines": { body: { pipelines: [] } }, "GET /api/v1/repos/o/r": { body: { repo: { default_branch: "main" } } } };

describe("runQuery", () => {
  it("maps menus to server parameters", () => {
    expect(runQuery({ ...NO_FILTERS, pipeline: "ci", branch: "dev", trigger: "pr", status: "failure" })).toBe("limit=30&pipeline=ci&ref=refs%2Fheads%2Fdev&trigger=pr&conclusion=failure");
    expect(runQuery({ ...NO_FILTERS, status: "running" })).toBe("limit=30&status=running");
  });
});

it("keeps the empty state when there are no Runs", async () => {
  mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/runs": page([]) });
  render(<Router><RunList owner="o" repo="r" /></Router>);
  expect(await screen.findByText("No Runs yet")).toBeInTheDocument();
});

it("lists Runs, filters by the text box, shows the runtime banner and the Run Pipeline button for writers", async () => {
  mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/runs": page([run(2, { title: "Fix flaky test" }), run(1)], { runner_notice: "No container runtime reachable at /x.sock", can_write: true }) });
  render(<Router><RunList owner="o" repo="r" /></Router>);
  expect(await screen.findByText("Fix flaky test")).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("No container runtime reachable at /x.sock");
  expect(screen.getByRole("button", { name: "Run Pipeline" })).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Filter Runs"), "flaky");
  expect(screen.queryByText("Run 1")).toBeNull();
  await userEvent.clear(screen.getByLabelText("Filter Runs"));
  await userEvent.type(screen.getByLabelText("Filter Runs"), "zzz");
  expect(screen.getByText("No Runs match these filters.")).toBeInTheDocument();
});

it("hides Run Pipeline from readers", async () => {
  mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/runs": page([run(1)]) });
  render(<Router><RunList owner="o" repo="r" /></Router>);
  await screen.findByText("Run 1");
  expect(screen.queryByRole("button", { name: "Run Pipeline" })).toBeNull();
});

it("re-queries the server when a menu filter changes", async () => {
  const calls = mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/runs": page([run(1)]) });
  render(<Router><RunList owner="o" repo="r" /></Router>);
  await screen.findByText("Run 1");
  await userEvent.click(screen.getByRole("button", { name: "Filter by status" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /failure/ }));
  await waitFor(() => expect(calls.length).toBeGreaterThan(3));
});

it("shows cross-Repository Runs with their Repository on /runs", async () => {
  mockFetch({ "GET /api/v1/runs": page([run(4, { owner: "acme", repo: "web" })]) });
  render(<Router><RunList /></Router>);
  expect(await screen.findByText(/acme\/web · CI #4/)).toBeInTheDocument();
  expect(screen.getByRole("link")).toHaveAttribute("href", "/acme/web/runs/4");
});

it("reports a load failure", async () => {
  mockFetch({});
  render(<Router><RunList /></Router>);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load Runs");
});
