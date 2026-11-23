import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { ActivityFeed } from "./ActivityFeed";

const item = (id: string, actor: string, over = {}) => ({ id, type: "pull.opened", actor, owner: "acme", repo: "demo", number: 3, title: "Add retry", created_at: new Date().toISOString(), ...over });

it("lists feed items with a link to the target and filters to mine", async () => {
  mockFetch({ "GET /api/v1/feed": { body: { items: [item("1", "daniel"), item("2", "bob", { type: "push", number: undefined, title: undefined, ref: "refs/heads/main" })], next_cursor: "" } } });
  render(<Router><ActivityFeed context="me" mine={false} me="daniel" /></Router>);
  expect(await screen.findByText("Add retry")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "acme/demo#3" })).toHaveAttribute("href", "/acme/demo/pulls/3");
  expect(screen.getByText(/pushed to/)).toBeInTheDocument();
});

it("mine hides other people's actions", async () => {
  mockFetch({ "GET /api/v1/feed": { body: { items: [item("1", "daniel"), item("2", "bob", { title: "Bob's PR" })], next_cursor: "" } } });
  render(<Router><ActivityFeed context="me" mine me="daniel" /></Router>);
  expect(await screen.findByText("Add retry")).toBeInTheDocument();
  expect(screen.queryByText("Bob's PR")).toBeNull();
});

it("shows an empty state and loads more by cursor", async () => {
  mockFetch({ "GET /api/v1/feed": { body: { items: [], next_cursor: "" } } });
  const { unmount } = render(<Router><ActivityFeed context="me" mine={false} me="d" /></Router>);
  expect(await screen.findByText("No activity yet")).toBeInTheDocument();
  unmount();
  const calls = mockFetch({ "GET /api/v1/feed": { body: { items: [item("1", "daniel")], next_cursor: "20" } } });
  render(<Router><ActivityFeed context="acme" mine={false} me="d" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Load more" }));
  expect(calls.length).toBe(2);
});
