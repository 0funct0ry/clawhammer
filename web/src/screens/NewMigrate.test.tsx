import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { NewMigrate } from "./NewMigrate";

const preview = { name: "atlas", description: "", default_branch: "main", private: false, size_kb: 1, web_url: "", token_login: "octocat", warnings: [], counts: { labels: 3, milestones: 1, issues: 40, pull_requests: 7, releases: -1 } };

it("previews what would be imported, then starts the migration with the chosen options", async () => {
  const calls = mockFetch({
    "POST /api/v1/migrations/preview": { body: preview },
    "POST /api/v1/migrations": { status: 202, body: { id: "m1", status: "queued" } },
  });
  render(<NewMigrate />);
  expect(screen.getByRole("heading", { name: "Migrate a Repository" })).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Repository URL"), "https://github.com/o/atlas");
  await userEvent.click(screen.getByRole("button", { name: "Check source" }));
  expect(await screen.findByText("40 Issues")).toBeInTheDocument();
  expect(screen.getByText("? Releases")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Map authors to local users"), "octocat=daniel");
  await userEvent.click(screen.getByRole("button", { name: "Start migration" }));
  const post = calls.find((c) => c.key === "POST /api/v1/migrations")!;
  const body = JSON.parse(String(post.init?.body));
  expect(body).toMatchObject({ provider: "github", name: "atlas", visibility: "private", authors: { octocat: "daniel" }, as_mirror: false });
});

it("shows a malformed author line and the server's refusal inline", async () => {
  mockFetch({ "POST /api/v1/migrations/preview": { status: 400, body: { rule: "remote.url.private", detail: "address is private" } } });
  render(<NewMigrate />);
  await userEvent.type(screen.getByLabelText("Repository URL"), "http://10.0.0.1/x/y");
  await userEvent.click(screen.getByRole("button", { name: "Check source" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("private");
  await userEvent.type(screen.getByLabelText("Map authors to local users"), "nonsense");
  expect(screen.getAllByRole("alert").some((a) => a.textContent?.includes("remote=local"))).toBe(true);
  expect(screen.getByRole("button", { name: "Start migration" })).toBeDisabled();
});
