import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { repoBody } from "./browseScreens.fixtures";
import { bug } from "./issues.fixtures";
import { NewIssue } from "./NewIssue";

const tpl = { file: "bug.md", name: "Bug report", about: "", labels: ["bug"], assignees: [], body: "## Steps" };
const routes = () => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/issue-templates": { body: { templates: [tpl] } },
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug] } },
  "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } },
  "GET /api/v1/mentionables": { body: { principals: [] } },
  "POST /api/v1/repos/bob/atlas-api/issues": { body: { number: 9 } },
});

it("fills the form from a template and creates the Issue with its labels", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes());
  render(<Router><NewIssue owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("radio", { name: "Bug report" }));
  expect(screen.getByLabelText("Issue body")).toHaveValue("## Steps");
  await userEvent.type(screen.getByLabelText("Title"), "It breaks");
  await userEvent.click(screen.getByRole("button", { name: "Create Issue" }));
  await waitFor(() => expect(window.location.pathname).toBe("/bob/atlas-api/issues/9"));
  const post = calls.find((c) => c.key === "POST /api/v1/repos/bob/atlas-api/issues");
  expect(JSON.parse(String(post?.init?.body))).toMatchObject({ title: "It breaks", body: "## Steps", labels: ["bug"] });
});

it("requires a title and picks a label from the sidebar before creation", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes());
  render(<Router><NewIssue owner="bob" repo="atlas-api" /></Router>);
  await screen.findByRole("radio", { name: "Blank issue" });
  await userEvent.click(screen.getByRole("button", { name: "Edit labels" }));
  await userEvent.click(await screen.findByRole("option", { name: /bug/ }));
  await userEvent.type(screen.getByLabelText("Title"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Create Issue" }));
  await waitFor(() => expect(calls.some((c) => c.key.startsWith("POST"))).toBe(true));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("POST"))?.init?.body)).labels).toEqual(["bug"]);
});
