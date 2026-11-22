import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { bug, issue } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { NewIssueDialog } from "./NewIssueDialog";

const routes = {
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug] } },
  "GET /api/v1/repos/bob/atlas-api/issue-templates": { body: { templates: [{ file: "bug.md", name: "Bug report", about: "Broken", labels: ["bug"], assignees: [], body: "## Steps" }] } },
};

it("requires a title", async () => {
  mockFetch(routes);
  render(<NewIssueDialog open owner="bob" repo="atlas-api" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Create Issue" }));
  expect(screen.getByRole("alert")).toHaveTextContent("A title is required.");
});

it("fills the body and labels from a template and creates the Issue", async () => {
  const calls = mockFetch({ ...routes, "POST /api/v1/repos/bob/atlas-api/issues": { status: 201, body: issue(1) } });
  const created = vi.fn();
  render(<NewIssueDialog open owner="bob" repo="atlas-api" onClose={() => {}} onCreated={created} />);
  await userEvent.type(screen.getByLabelText("Issue title"), "Retry is flaky");
  await userEvent.click(await screen.findByRole("button", { name: "Template" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /Bug report/ }));
  expect(screen.getByLabelText("Issue body")).toHaveValue("## Steps");
  await userEvent.click(screen.getByRole("button", { name: "Create Issue" }));
  expect(created).toHaveBeenCalled();
  const post = calls.find((c) => c.key === "POST /api/v1/repos/bob/atlas-api/issues")!;
  expect(JSON.parse(String(post.init?.body))).toMatchObject({ title: "Retry is flaky", body: "## Steps", labels: ["bug"] });
});

it("shows the server's refusal inline", async () => {
  mockFetch({ ...routes, "POST /api/v1/repos/bob/atlas-api/issues": { status: 403, body: { rule: "issue.triage_required", detail: "you need write access" } } });
  render(<NewIssueDialog open owner="bob" repo="atlas-api" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.type(screen.getByLabelText("Issue title"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Create Issue" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("you need write access");
});
