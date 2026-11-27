import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { CollaboratorsPanel } from "./CollaboratorsPanel";

const grants = [{ subject_kind: "team", subject_id: "t", slug: "backend", name: "backend", role: "write" }, { subject_kind: "principal", subject_id: "u", slug: "tom", name: "Tom", role: "read" }];

it("lists Team and user grants and removes a Team grant", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/acme/atlas/access": { body: { grants } }, "DELETE /api/v1/repos/acme/atlas/teams/backend": { status: 204 } });
  render(<CollaboratorsPanel owner="acme" repo="atlas" orgOwned />);
  expect(await screen.findByText("Team backend")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Remove backend" }));
  await vi.waitFor(() => expect(calls.some((c) => c.key === "DELETE /api/v1/repos/acme/atlas/teams/backend")).toBe(true));
});

it("adds people through the dialog with the chosen role, hiding Team on personal Repositories", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/bob/atlas/access": { body: { grants: [] } }, "GET /api/v1/users": { body: { users: [] } }, "PUT /api/v1/repos/bob/atlas/collaborators/tom": { status: 204 } });
  render(<CollaboratorsPanel owner="bob" repo="atlas" orgOwned={false} />);
  expect(await screen.findByText("No direct grants")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Add people" }));
  expect(screen.queryByLabelText("Team")).toBeNull();
  await userEvent.type(screen.getByLabelText("Username"), "tom");
  await userEvent.click(screen.getByRole("radio", { name: "admin" }));
  await userEvent.click(screen.getByRole("button", { name: "Add" }));
  await vi.waitFor(() => expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))?.init?.body)).role).toBe("admin"));
});

it("changes a grant's role from its row", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/acme/atlas/access": { body: { grants } }, "PUT /api/v1/repos/acme/atlas/collaborators/tom": { status: 204 } });
  render(<CollaboratorsPanel owner="acme" repo="atlas" orgOwned />);
  const group = await screen.findByRole("radiogroup", { name: "Role of tom" });
  await userEvent.click(within(group).getByRole("radio", { name: "admin" }));
  await vi.waitFor(() => expect(JSON.parse(String(calls.find((c) => c.key === "PUT /api/v1/repos/acme/atlas/collaborators/tom")?.init?.body)).role).toBe("admin"));
});

it("surfaces the server's refusal", async () => {
  mockFetch({ "GET /api/v1/repos/acme/atlas/access": { status: 403, body: { rule: "repo.admin_required", detail: "you need admin rights on this Repository" } } });
  render(<CollaboratorsPanel owner="acme" repo="atlas" orgOwned />);
  expect(await screen.findByRole("alert")).toHaveTextContent("admin rights");
});
