import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { signInAs } from "../../test-utils/session";
import { DeleteFileDialog } from "./DeleteFileDialog";

it("loads the blob sha and deletes the file with it", async () => {
  signInAs();
  const onDone = vi.fn();
  const calls = mockFetch({
    "GET /api/v1/repos/a/b/contents/src/x.go": { body: { ref: "main", path: "src/x.go", editable: true, sha: "abc", preview: { branch: "main", direct_allowed: true, can_write: true, archived: false } } },
    "DELETE /api/v1/repos/a/b/contents/src/x.go": { body: { commit: "c1", branch: "main", new_branch: false } },
  });
  render(<DeleteFileDialog open onClose={() => {}} owner="a" repo="b" refName="main" path="src/x.go" onDone={onDone} />);
  await waitFor(() => expect(calls.some((c) => c.key.startsWith("GET"))).toBe(true));
  await userEvent.click(screen.getByRole("button", { name: "Delete file" }));
  await waitFor(() => expect(onDone).toHaveBeenCalledWith("main", false));
  const del = calls.find((c) => c.key.startsWith("DELETE"))!;
  expect(JSON.parse(String(del.init?.body))).toMatchObject({ sha: "abc", branch: "main", message: "Delete x.go" });
});
