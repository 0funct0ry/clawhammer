import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";
import { Admin } from "./Admin";

beforeEach(() => sessionStore.set({ status: "authed", user: { id: "1", username: "boss", display_name: "Boss", is_site_admin: true, created_at: "" } }));

it("groups the menu and shows honest empty states for sections without a back end", async () => {
  mockFetch({ "GET /api/v1/runners": { body: { runners: [], registration_tokens: [] } } });
  render(<Router><Admin section="runners" /></Router>);
  expect(await screen.findByText("No Runners yet")).toBeInTheDocument();
  for (const l of ["Dashboard", "Tasks and queues", "Users", "Invites", "Organizations", "Repositories", "Storage", "Runners", "Mirrors", "Configuration", "Audit log"]) {
    expect(screen.getByRole("link", { name: l })).toBeInTheDocument();
  }
  expect(screen.getByRole("link", { name: "Runners" })).toHaveAttribute("aria-current", "page");
});

it("404s unknown sections", async () => {
  render(<Router><Admin section="nope" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});
