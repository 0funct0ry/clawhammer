import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { EditFile } from "./EditFile";

const repo = { repo: { id: "1", owner: "a", name: "b", description: "", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "" }, clone: { http: "" } };

it("loads a file, commits an edit with the blob sha and opens the file", async () => {
  signInAs();
  const calls = mockFetch({
    "GET /api/v1/repos/a/b": { body: repo },
    "GET /api/v1/repos/a/b/blob/main/README.md": { body: { ref: "main", kind: "text", sha: "x", path: "README.md", name: "README.md", size: 3, mode: "100644", line_count: 1 } },
    "GET /api/v1/repos/a/b/contents/README.md": { body: { ref: "main", path: "README.md", editable: true, sha: "s1", content: "hi\n", preview: { branch: "main", direct_allowed: true, can_write: true, archived: false } } },
    "PUT /api/v1/repos/a/b/contents/README.md": { body: { commit: "c", branch: "main", new_branch: false } },
  });
  render(<Router><EditFile owner="a" repo="b" mode="edit" rest="main/README.md" /></Router>);
  const field = await screen.findByLabelText("File contents");
  await userEvent.type(field, "x");
  await userEvent.click(screen.getByRole("button", { name: "Commit changes…" }));
  await userEvent.click(await screen.findByRole("button", { name: "Commit changes" }));
  await waitFor(() => expect(window.location.pathname).toBe("/a/b/blob/main/README.md"));
  const put = calls.find((c) => c.key.startsWith("PUT"))!;
  expect(JSON.parse(String(put.init?.body))).toMatchObject({ sha: "s1", branch: "main" });
});

it("explains why a binary file cannot be edited", async () => {
  mockFetch({
    "GET /api/v1/repos/a/b": { body: repo },
    "GET /api/v1/repos/a/b/blob/main/x.png": { body: { ref: "main", kind: "binary", sha: "x", path: "x.png", name: "x.png", size: 3, mode: "100644", line_count: 0 } },
    "GET /api/v1/repos/a/b/contents/x.png": { body: { ref: "main", path: "x.png", editable: false, reason: "binary, oversize or linked files cannot be edited here; use Git" } },
  });
  render(<Router><EditFile owner="a" repo="b" mode="edit" rest="main/x.png" /></Router>);
  expect(await screen.findByText(/use Git/)).toBeInTheDocument();
});

it("flags unknown CODEOWNERS owners as you type", async () => {
  signInAs();
  mockFetch({
    "GET /api/v1/repos/a/b": { body: repo },
    "GET /api/v1/repos/a/b/blob/main/CODEOWNERS": { body: { ref: "main", kind: "text", sha: "x", path: "CODEOWNERS", name: "CODEOWNERS", size: 3, mode: "100644", line_count: 1 } },
    "GET /api/v1/repos/a/b/contents/CODEOWNERS": { body: { ref: "main", path: "CODEOWNERS", editable: true, sha: "s", content: "* @ghost\n" } },
    "POST /api/v1/repos/a/b/codeowners/check": { body: { unknown: ["ghost"] } },
  });
  render(<Router><EditFile owner="a" repo="b" mode="edit" rest="main/CODEOWNERS" /></Router>);
  expect(await screen.findByText(/Unknown owners: @ghost/)).toBeInTheDocument();
});

it("validates Pipeline files as you type and offers a dry run on an existing one", async () => {
  signInAs();
  mockFetch({
    "GET /api/v1/repos/a/b": { body: repo },
    "GET /api/v1/repos/a/b/blob/main/.clawhammer/pipeline.yaml": { body: { ref: "main", kind: "text", sha: "x", path: ".clawhammer/pipeline.yaml", name: "pipeline.yaml", size: 3, mode: "100644", line_count: 1 } },
    "GET /api/v1/repos/a/b/contents/.clawhammer/pipeline.yaml": { body: { ref: "main", path: ".clawhammer/pipeline.yaml", editable: true, sha: "s1", content: "version: 1\n", preview: { branch: "main", direct_allowed: true, can_write: true, archived: false } } },
    "POST /api/v1/pipelines/validate": { body: { files: [{ path: ".clawhammer/pipeline.yaml", ok: false, errors: [{ severity: "error", code: "pipeline.no_jobs", pointer: "/jobs", line: 1, col: 1, message: "A Pipeline needs at least one Job." }], warnings: [] }] } },
  });
  render(<Router><EditFile owner="a" repo="b" mode="edit" rest="main/.clawhammer/pipeline.yaml" /></Router>);
  expect(await screen.findByText("pipeline.no_jobs", {}, { timeout: 3000 })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Dry run" })).toBeInTheDocument();
});
