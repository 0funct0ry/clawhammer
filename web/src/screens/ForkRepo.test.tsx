import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { ForkRepo } from "./ForkRepo";

const repoDoc = { repo: { id: "1", owner: "acme", name: "demo", description: "", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "" }, clone: { http: "" } };

it("forks into the signed-in account and opens the fork", async () => {
  signInAs({ username: "daniel" });
  const calls = mockFetch({
    "GET /api/v1/repos/acme/demo": { body: repoDoc },
    "GET /api/v1/user/orgs": { body: { orgs: [] } },
    "POST /api/v1/repos/acme/demo/fork": { status: 201, body: { ...repoDoc, repo: { ...repoDoc.repo, owner: "daniel" } } },
  });
  render(<Router><ForkRepo owner="acme" repo="demo" /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Create fork" }));
  await waitFor(() => expect(window.location.pathname).toBe("/daniel/demo"));
  const post = calls.find((c) => c.key.startsWith("POST"))!;
  expect(JSON.parse(String(post.init?.body))).toEqual({ owner: "daniel", name: "demo", default_branch_only: false });
});

it("shows the server's message when you already have a fork", async () => {
  signInAs({ username: "daniel" });
  mockFetch({
    "GET /api/v1/repos/acme/demo": { body: repoDoc },
    "POST /api/v1/repos/acme/demo/fork": { status: 409, body: { rule: "repo.fork_exists", detail: "you already have a fork: daniel/demo" } },
  });
  render(<Router><ForkRepo owner="acme" repo="demo" /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Create fork" }));
  expect(await screen.findByText(/you already have a fork: daniel\/demo/)).toBeInTheDocument();
});
