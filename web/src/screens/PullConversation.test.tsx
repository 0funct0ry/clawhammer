import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { PullConversation } from "./PullConversation";
import { pullDoc, status } from "./pulls.fixtures";

const api = "/api/v1/repos/bob/atlas-api";
const user = { id: "U1", username: "bob", display_name: "Bob", email: "b@x", is_site_admin: false } as never;

it("closes a Pull Request from the composer and asks the page to reload", async () => {
  const calls = mockFetch({ [`PATCH ${api}/pulls/1`]: { body: {} }, [`GET ${api}/labels`]: { body: { labels: [] } } });
  const changed = vi.fn();
  render(<PullConversation owner="bob" repo="atlas-api" doc={pullDoc(1)} status={status()} user={user} onChange={changed} />);
  await userEvent.click(screen.getByRole("button", { name: "Close Pull Request" }));
  await waitFor(() => expect(changed).toHaveBeenCalled());
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PATCH"))?.init?.body))).toEqual({ state: "closed" });
});

it("offers Reopen for a closed unmerged Pull Request and hides the composer for visitors", () => {
  mockFetch({});
  const { rerender } = render(<PullConversation owner="bob" repo="atlas-api" doc={pullDoc(1, { state: "closed" })} status={status()} user={user} onChange={() => {}} />);
  expect(screen.getByRole("button", { name: "Reopen" })).toBeInTheDocument();
  rerender(<PullConversation owner="bob" repo="atlas-api" doc={pullDoc(1)} status={status()} user={undefined} onChange={() => {}} />);
  expect(screen.getByText("Sign in to comment.")).toBeInTheDocument();
});
