import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { OrgTeamsPanel } from "./OrgTeamsPanel";

it("shows the empty state and creates a Team with the chosen default role", async () => {
  let teams: unknown[] = [];
  const calls = mockFetch({
    "GET /api/v1/orgs/acme/teams": () => ({ body: { teams } }),
    "POST /api/v1/orgs/acme/teams": (init) => { teams = [{ id: "t1", slug: "backend", name: "backend", default_role: JSON.parse(String(init?.body)).default_role }]; return { status: 201, body: {} }; },
  });
  render(<Router><OrgTeamsPanel org="acme" /></Router>);
  expect(await screen.findByText("No Teams yet")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Team name"), "backend");
  await userEvent.click(screen.getByRole("radio", { name: "write" }));
  await userEvent.click(screen.getByRole("button", { name: "Create Team" }));
  expect(await screen.findByText("backend")).toBeInTheDocument();
  expect(JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/orgs/acme/teams")?.init?.body)).default_role).toBe("write");
});
