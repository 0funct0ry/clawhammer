import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { NewRepo } from "./NewRepo";

it("creates a private Repository with a README and opens it", async () => {
  signInAs();
  window.history.pushState(null, "", "/new/repo");
  const calls = mockFetch({ "GET /api/v1/orgs": { body: { orgs: [] } }, "POST /api/v1/repos": { status: 201, body: { repo: { owner: "daniel", name: "demo" } } } });
  render(<Router><NewRepo /></Router>);
  expect(screen.getByRole("radio", { name: /Private/ })).toBeChecked();
  expect(screen.queryByRole("radio", { name: /Internal/ })).toBeNull();
  const create = screen.getByRole("button", { name: "Create Repository" });
  expect(create).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Repository name"), "demo");
  await userEvent.click(create);
  await waitFor(() => expect(window.location.pathname).toBe("/daniel/demo"));
  const body = JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/repos")?.init?.body));
  expect(body).toMatchObject({ name: "demo", visibility: "private", readme: true });
});

it("shows the server error", async () => {
  signInAs();
  mockFetch({ "GET /api/v1/orgs": { body: { orgs: [] } }, "POST /api/v1/repos": { status: 409, body: { rule: "repo.exists", title: "Repository already exists" } } });
  render(<Router><NewRepo /></Router>);
  await userEvent.type(screen.getByLabelText("Repository name"), "demo");
  await userEvent.click(screen.getByRole("button", { name: "Create Repository" }));
  expect(await screen.findByRole("alert")).toBeInTheDocument();
});

it("prefills the template from the query and creates from it without a README", async () => {
  signInAs();
  window.history.pushState(null, "", "/new/repo?template=acme/starter");
  const calls = mockFetch({ "GET /api/v1/orgs": { body: { orgs: [] } }, "POST /api/v1/repos": { status: 201, body: { repo: { owner: "daniel", name: "app" } } } });
  render(<Router><NewRepo /></Router>);
  expect(screen.getByLabelText("Template (optional)")).toHaveValue("acme/starter");
  expect(screen.queryByRole("checkbox", { name: /README/ })).toBeNull();
  await userEvent.type(screen.getByLabelText("Repository name"), "app");
  await userEvent.click(screen.getByRole("button", { name: "Create Repository" }));
  await waitFor(() => expect(window.location.pathname).toBe("/daniel/app"));
  const body = JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/repos")?.init?.body));
  expect(body).toMatchObject({ template: "acme/starter", readme: false });
});
