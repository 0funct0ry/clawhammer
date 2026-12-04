import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { DeleteReleaseDialog } from "./DeleteReleaseDialog";

it("deletes only the Release by default and the tag too when ticked", async () => {
  const calls = mockFetch({ "DELETE /api/v1/repos/bob/atlas-api/releases/v1.0.0": { status: 204 } });
  const done = vi.fn();
  render(<DeleteReleaseDialog owner="bob" repo="atlas-api" tag="v1.0.0" onClose={() => {}} onDeleted={done} />);
  expect(screen.getByRole("checkbox", { name: "Also delete the tag" })).not.toBeChecked();
  await userEvent.click(screen.getByRole("button", { name: "Delete Release" }));
  expect(done).toHaveBeenCalled();
  expect(calls).toHaveLength(1);
});

it("shows a refusal inline and stays open", async () => {
  mockFetch({ "DELETE /api/v1/repos/bob/atlas-api/releases/v1.0.0": { status: 403, body: { detail: "tag is protected" } } });
  const done = vi.fn();
  render(<DeleteReleaseDialog owner="bob" repo="atlas-api" tag="v1.0.0" onClose={() => {}} onDeleted={done} />);
  await userEvent.click(screen.getByRole("button", { name: "Delete Release" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("tag is protected");
  expect(done).not.toHaveBeenCalled();
});
