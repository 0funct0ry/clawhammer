import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { sessionStore } from "../lib/session";
import { repoBody } from "./browseScreens.fixtures";
import { RepoMilestones } from "./RepoMilestones";

const ms = (id: string, title: string, state: "open" | "closed", o = 1, c = 3) => ({ id, title, description: "", due_on: null, state, open_issues: o, closed_issues: c });
const routes = (extra = {}) => ({
  "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
  "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [ms("1", "v1.0", "open"), ms("2", "v0.9", "closed")] } },
  ...extra,
});
afterEach(() => sessionStore.set({ status: "anon" }));

it("shows open Milestones with progress and switches to closed", async () => {
  mockFetch(routes());
  render(<Router><RepoMilestones owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("v1.0")).toBeInTheDocument();
  expect(screen.getByText(/75% complete · 1 open · 3 closed/)).toBeInTheDocument();
  expect(screen.queryByText("v0.9")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "1 Closed" }));
  expect(screen.getByText("v0.9")).toBeInTheDocument();
});

it("closes a Milestone and deletes another after typing its title", async () => {
  signInAs({ username: "bob" });
  const calls = mockFetch(routes({ "PATCH /api/v1/repos/bob/atlas-api/milestones/v1.0": { body: {} }, "DELETE /api/v1/repos/bob/atlas-api/milestones/v1.0": { status: 204 } }));
  render(<Router><RepoMilestones owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Close v1.0" }));
  const patch = calls.find((c) => c.key.startsWith("PATCH"));
  expect(JSON.parse(String(patch?.init?.body)).state).toBe("closed");
  await userEvent.click(await screen.findByRole("button", { name: "Delete v1.0" }));
  await userEvent.type(screen.getByRole("textbox", { name: /Type v1.0/ }), "v1.0");
  await userEvent.click(screen.getByRole("button", { name: "Delete Milestone" }));
  expect(calls.map((c) => c.key)).toContain("DELETE /api/v1/repos/bob/atlas-api/milestones/v1.0");
});
