import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { TopBar } from "./TopBar";
import { signInAs } from "../test-utils/session";

const mount = () => render(<Router><TopBar onPalette={() => {}} onTheme={() => {}} /></Router>);
beforeEach(() => { signInAs(); setShowAgents(false); window.history.pushState(null, "", "/"); });

it("has the navigation links, the search box and the notifications bell", async () => {
  window.history.pushState(null, "", "/");
  const pal = vi.fn();
  render(<Router><TopBar onPalette={pal} onTheme={() => {}} /></Router>);
  const nav = screen.getByRole("navigation", { name: "Primary" });
  for (const t of ["Issues", "Pull Requests", "Milestones", "Explore"]) expect(nav).toHaveTextContent(t);
  expect(nav).not.toHaveTextContent("Agents");
  expect(await screen.findByRole("button", { name: /^Notifications/ })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Search or jump to" }));
  expect(pal).toHaveBeenCalled();
});

it("shows Agents when agent features are on", () => {
  setShowAgents(true);
  mount();
  expect(screen.getByRole("navigation", { name: "Primary" })).toHaveTextContent("Agents");
});

it("the + menu: New Repository, New Migration and New Organization; Issue entry only inside a Repository", async () => {
  mount();
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  expect(screen.getAllByRole("menuitem").map((e) => e.textContent)).toEqual(["New Repository", "New Migration", "New Organization"]);
  await userEvent.click(screen.getByRole("menuitem", { name: "New Organization" }));
  expect(window.location.pathname).toBe("/new/org");
});

it("the + menu offers New Issue for the current Repository", async () => {
  window.history.pushState(null, "", "/acme/demo");
  mount();
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  expect(screen.getByRole("menuitem", { name: "New Issue in demo" })).toBeInTheDocument();
});

it("menus open with the keyboard and close on Escape", async () => {
  mount();
  screen.getByRole("button", { name: "Create" }).focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("menu", { name: "Create" })).toBeInTheDocument();
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("menu")).toBeNull();
});

it("avatar menu shows Settings, Site administration only for admins, theme, shortcuts and sign out", async () => {
  const { unmount } = mount();
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  expect(screen.getByText(/@daniel · site admin/)).toBeInTheDocument();
  for (const n of ["Your profile", "Starred", "Settings", "Site administration", "Toggle theme", "Keyboard shortcuts", "Sign out"]) expect(screen.getByRole("menuitem", { name: new RegExp(n) })).toBeInTheDocument();
  unmount();
  signInAs({ username: "bob", display_name: "Bob Stone", is_site_admin: false });
  mount();
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  expect(screen.queryByRole("menuitem", { name: "Site administration" })).toBeNull();
});

it("the demo agent toggle exists only in dev builds", () => {
  vi.stubEnv("DEV", false);
  mount();
  expect(screen.queryByRole("button", { name: /toggle agent features/ })).toBeNull();
  vi.unstubAllEnvs();
});
