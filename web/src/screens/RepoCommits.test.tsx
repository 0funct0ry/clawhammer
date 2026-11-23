import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCommits } from "./RepoCommits";

const commit = (s: string, subject: string, extra = {}) => ({ sha: s, subject, author: person, committer: person, parents: [], signed: false, ...extra });
const base = { "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: { items: [{ name: "main", kind: "branch", sha, ahead: 0, behind: 0 }] } }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } } };

it("lists commits grouped by day with the lane graph and pages Older / Newer", async () => {
  let n = 0;
  const calls = mockFetch({
    ...base,
    "GET /api/v1/repos/bob/atlas-api/commits": () => (n++ % 2 === 0
      ? { body: { ref: "main", items: [commit(sha, "first", { graph: { col: 0, cols: 1, edges: [] } })], next_cursor: "1" } }
      : { body: { ref: "main", items: [commit("b".repeat(40), "second", { signed: true, verification: "verified" })] } }),
  });
  render(<Router><RepoCommits owner="bob" repo="atlas-api" rest="main" /></Router>);
  expect(await screen.findByText("first")).toBeInTheDocument();
  expect(screen.getByTestId("lane-graph")).toBeInTheDocument();
  expect(screen.getByRole("region", { name: /Commits on/ })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Newer" })).toBeDisabled();
  await userEvent.click(screen.getByRole("button", { name: "Older" }));
  expect(await screen.findByText("second")).toBeInTheDocument();
  expect(screen.getByText("Verified")).toBeInTheDocument();
  expect(calls.filter((c) => c.key.endsWith("/commits")).length).toBe(2);
  await userEvent.click(screen.getByRole("button", { name: "Newer" }));
  expect(await screen.findByText("first")).toBeInTheDocument();
});

it("sends the search and author filters to the API and explains an empty result", async () => {
  const urls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    urls.push(String(url));
    const u = String(url);
    const body = u.includes("/commits") ? { ref: "main", items: u.includes("q=zzz") ? [] : [commit(sha, "first")] } : u.endsWith("/refs/branches") || u.endsWith("/refs/tags") ? { items: [] } : repoBody;
    return new Response(JSON.stringify(body), { status: 200 });
  }));
  render(<Router><RepoCommits owner="bob" repo="atlas-api" rest="main" /></Router>);
  await screen.findByText("first");
  await userEvent.type(screen.getByLabelText("Search commits"), "zzz");
  await userEvent.type(screen.getByLabelText("Author"), "ann");
  expect(await screen.findByText("No commits match your search.")).toBeInTheDocument();
  await waitFor(() => expect(urls.some((u) => u.includes("q=zzz") && u.includes("author=ann"))).toBe(true));
});

it("copies the SHA and links to the tree at that commit", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/commits": { body: { ref: "main", items: [commit(sha, "first")] } } });
  render(<Router><RepoCommits owner="bob" repo="atlas-api" rest="main" /></Router>);
  expect(await screen.findByRole("link", { name: /Browse files at/ })).toHaveAttribute("href", `/bob/atlas-api/tree/${sha}`);
  expect(screen.getByRole("button", { name: /Copy SHA/ })).toBeInTheDocument();
});
