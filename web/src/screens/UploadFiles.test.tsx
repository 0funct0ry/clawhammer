import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { UploadFiles } from "./UploadFiles";

it("collects files under the directory, lets you remove one and uploads the rest", async () => {
  signInAs();
  const calls = mockFetch({
    "GET /api/v1/repos/a/b": { body: { repo: { id: "1", owner: "a", name: "b", description: "", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "" }, clone: { http: "" } } },
    "GET /api/v1/repos/a/b/tree/main/docs": { body: { ref: "main", kind: "tree", sha: "s", path: "docs", entries: [] } },
    "POST /api/v1/repos/a/b/contents": { status: 201, body: { commit: "c", branch: "main", new_branch: false } },
  });
  render(<Router><UploadFiles owner="a" repo="b" rest="main/docs" /></Router>);
  const input = await screen.findByLabelText("Choose files");
  await userEvent.upload(input, [new File(["1"], "one.txt"), new File(["2"], "two.txt")]);
  expect(screen.getByText("docs/one.txt")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Remove docs/two.txt" }));
  expect(screen.queryByText("docs/two.txt")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Commit changes…" }));
  await userEvent.click(screen.getByRole("button", { name: "Commit changes" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/a/b/contents")).toBe(true));
});
