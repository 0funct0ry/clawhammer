import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { IssueNotifications } from "./IssueNotifications";

const people = [{ id: "U1", slug: "bob", kind: "user" }, { id: "U2", slug: "vera", kind: "user" }];

it("subscribes and unsubscribes and counts participants", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/o/r/issues/1/subscription": { body: { subscribed: false, participants: people } },
    "PUT /api/v1/repos/o/r/issues/1/subscription": { body: { subscribed: true, participants: people } },
    "DELETE /api/v1/repos/o/r/issues/1/subscription": { body: { subscribed: false, participants: people } },
  });
  render(<IssueNotifications base="/repos/o/r/issues/1" signedIn />);
  expect(await screen.findByText("2 participants")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Subscribe" }));
  expect(await screen.findByRole("button", { name: "Unsubscribe" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Unsubscribe" }));
  expect(await screen.findByRole("button", { name: "Subscribe" })).toBeInTheDocument();
  expect(calls.map((c) => c.key)).toContain("PUT /api/v1/repos/o/r/issues/1/subscription");
});

it("only shows participants when signed out", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/issues/1/subscription": { body: { subscribed: false, participants: people } } });
  render(<IssueNotifications base="/repos/o/r/issues/1" signedIn={false} />);
  expect(await screen.findByText("2 participants")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Subscribe" })).toBeNull();
});
