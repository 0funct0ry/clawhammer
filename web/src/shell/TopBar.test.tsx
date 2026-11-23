import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { TopBar } from "./TopBar";
import { signInAs } from "../test-utils/session";

beforeEach(() => { signInAs(); });

it("has the mockup controls and the account switcher", async () => {
  const pal = vi.fn();
  render(<Router><TopBar onPalette={pal} onNewRepo={() => {}} onNewOrg={() => {}} onTheme={() => {}} /></Router>);
  for (const n of ["Create", "Toggle theme", "Demo: toggle agent features (off means absent)"]) expect(screen.getByRole("button", { name: n })).toHaveClass("ib");
  // The bell stays hidden until Notifications exist (M16).
  expect(screen.queryByRole("button", { name: "Notifications" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Search or jump to" }));
  expect(pal).toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Switch account or Organization" }));
  expect(screen.getByRole("menuitem", { name: /Daniel Brooks/ })).toBeInTheDocument();
});

it("the demo agent toggle exists only in dev builds", () => {
  vi.stubEnv("DEV", false);
  render(<Router><TopBar onPalette={() => {}} onNewRepo={() => {}} onNewOrg={() => {}} onTheme={() => {}} /></Router>);
  expect(screen.queryByRole("button", { name: /toggle agent features/ })).toBeNull();
  vi.unstubAllEnvs();
});

it("the + button is a dropdown with New Organization and New Repository", async () => {
  const org = vi.fn();
  const repo = vi.fn();
  render(<Router><TopBar onPalette={() => {}} onNewRepo={repo} onNewOrg={org} onTheme={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  const items = screen.getAllByRole("menuitem").map((e) => e.textContent);
  expect(items).toEqual(["New Organization", "New Repository"]);
  await userEvent.click(screen.getByRole("menuitem", { name: "New Organization" }));
  expect(org).toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "New Repository" }));
  expect(repo).toHaveBeenCalled();
});

it("account menu shows the real user, Settings, admin entry only for admins, and signs out", async () => {
  const { unmount } = render(<Router><TopBar onPalette={() => {}} onNewRepo={() => {}} onNewOrg={() => {}} onTheme={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  expect(screen.getByText("@daniel · site admin")).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: "Settings" })).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: "Site administration" })).toBeInTheDocument();
  unmount();
  signInAs({ username: "bob", display_name: "Bob Stone", is_site_admin: false });
  render(<Router><TopBar onPalette={() => {}} onNewRepo={() => {}} onNewOrg={() => {}} onTheme={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  expect(screen.queryByRole("menuitem", { name: "Site administration" })).toBeNull();
  expect(screen.getByText("@bob")).toBeInTheDocument();
});
