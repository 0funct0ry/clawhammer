import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { signInAs } from "../../test-utils/session";
import { PendingTransferBanner } from "./PendingTransferBanner";

it("shows the pending request and cancels it", async () => {
  signInAs();
  const calls = mockFetch({
    "GET /api/v1/repos/a/b/transfer": { body: { transfer: { id: "t", repo: "a/b", from_owner: "a", to: "acme", to_kind: "org", status: "pending", expires_at: "2026-12-05T00:00:00Z" } } },
    "DELETE /api/v1/repos/a/b/transfer": { status: 204 },
  });
  render(<PendingTransferBanner owner="a" repo="b" />);
  expect(await screen.findByText("Transfer to acme pending")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Cancel transfer" }));
  await waitFor(() => expect(calls.some((c) => c.key === "DELETE /api/v1/repos/a/b/transfer")).toBe(true));
  expect(screen.queryByText("Transfer to acme pending")).toBeNull();
});

it("shows nothing when there is no pending transfer", async () => {
  signInAs();
  mockFetch({});
  const { container } = render(<PendingTransferBanner owner="a" repo="b" />);
  await waitFor(() => expect(container).toBeEmptyDOMElement());
});
