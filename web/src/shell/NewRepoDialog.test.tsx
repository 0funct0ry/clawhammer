import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { NewRepoDialog } from "./NewRepoDialog";

beforeEach(() => signInAs({ username: "bob" }));

it("enables Create once a name is typed and picks visibility", async () => {
  render(<Router><NewRepoDialog open onClose={() => {}} /></Router>);
  expect(screen.getByRole("button", { name: "Create Repository" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Name"), "orbit");
  await userEvent.click(screen.getByRole("radio", { name: "public" }));
  expect(screen.getByRole("radio", { name: "public" })).toHaveClass("on");
  expect(screen.getByRole("button", { name: "Create Repository" })).toBeEnabled();
  expect(screen.queryByRole("radio", { name: "internal" })).toBeNull();
});

it("creates the Repository and closes", async () => {
  const calls = mockFetch({ "POST /api/v1/repos": { status: 201, body: { repo: { owner: "bob", name: "orbit" }, clone: { http: "x" } } } });
  const onClose = vi.fn();
  render(<Router><NewRepoDialog open onClose={onClose} /></Router>);
  await userEvent.type(screen.getByLabelText("Name"), "orbit");
  await userEvent.type(screen.getByLabelText("Description"), "Orbit");
  await userEvent.click(screen.getByLabelText("Initialise with a README"));
  await userEvent.click(screen.getByRole("button", { name: "Create Repository" }));
  expect(onClose).toHaveBeenCalled();
  expect(JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/repos")?.init?.body))).toEqual({ name: "orbit", description: "Orbit", visibility: "private", readme: true });
});

it("shows a name conflict from the server", async () => {
  mockFetch({ "POST /api/v1/repos": { status: 409, body: { rule: "repo.exists", detail: "a Repository with that name already exists" } } });
  render(<Router><NewRepoDialog open onClose={() => {}} /></Router>);
  await userEvent.type(screen.getByLabelText("Name"), "orbit");
  await userEvent.click(screen.getByRole("button", { name: "Create Repository" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("already exists");
});
