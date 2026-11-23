import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { usePath } from "../router/hooks";
import { setShowAgents } from "../lib/agentFeatures";
import { AppShell } from "./AppShell";
import { signInAs } from "../test-utils/session";

function Where() { return <span data-testid="p">{usePath()}</span>; }
const mount = () => render(<Router><AppShell><Where /><div data-row="" onClick={() => window.history.pushState(null, "", "/row")}>row one</div><div data-row="">row two</div></AppShell></Router>);

beforeEach(() => { signInAs(); setShowAgents(true); window.history.pushState(null, "", "/"); });

it("opens the grouped palette with Ctrl+K and navigates to the global lists", async () => {
  mount();
  await userEvent.keyboard("{Control>}k{/Control}");
  expect(screen.getByText("Go")).toHaveClass("grp");
  await userEvent.type(screen.getByLabelText("Command"), "pull requests{Enter}");
  expect(screen.getByTestId("p")).toHaveTextContent("/pulls");
});

it("supports g-sequences, ? sheet and Esc", async () => {
  mount();
  await userEvent.keyboard("gi");
  expect(screen.getByTestId("p")).toHaveTextContent("/issues");
  await userEvent.keyboard("gr");
  expect(screen.getByTestId("p")).toHaveTextContent("/runs");
  await userEvent.keyboard("?");
  expect(screen.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeInTheDocument();
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("j/k outline rows", async () => {
  mount();
  await userEvent.keyboard("jj");
  expect(screen.getByText("row two")).toHaveClass("sel");
  await userEvent.keyboard("k");
  expect(screen.getByText("row one")).toHaveClass("sel");
});

it("the top-bar agent toggle removes Agents and Leases from the rail", async () => {
  mount();
  const rail = screen.getByRole("navigation", { name: "Primary" });
  expect(rail).toHaveTextContent("Agents");
  await userEvent.click(screen.getByRole("button", { name: /toggle agent features/ }));
  expect(rail).not.toHaveTextContent("Leases");
  expect(screen.getByRole("status")).toHaveTextContent(/Agent features off/);
  await act(async () => { setShowAgents(true); });
});

it("rail has only real global entries: no fake Repositories, Teams, counts or footer", () => {
  mount();
  const rail = screen.getByRole("navigation", { name: "Primary" });
  for (const t of ["Home", "Issues", "Pull Requests", "Agents"]) expect(rail).toHaveTextContent(t);
  for (const t of ["atlas-api", "orbit-web", "backend", "embedded Runner"]) expect(rail).not.toHaveTextContent(t);
  expect(rail.querySelector(".n, .live")).toBeNull();
});

it("New Organization from the + menu opens its own dialog", async () => {
  mount();
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "New Organization" }));
  expect(screen.getByRole("dialog", { name: "New Organization" })).toBeInTheDocument();
  expect(screen.queryByRole("dialog", { name: "New Repository" })).toBeNull();
});
