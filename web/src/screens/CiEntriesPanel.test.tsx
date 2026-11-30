import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { CiEntriesPanel } from "./CiEntriesPanel";

const at = "2026-01-01T00:00:00Z";

it("lists secret names, marks inherited and overriding rows, and never shows values", async () => {
  mockFetch({ "GET /api/v1/repos/d/a/secrets": { body: { secrets: [
    { name: "TOKEN", scope: "repo", overrides: true, updated_at: at },
    { name: "ORG_ONLY", scope: "owner", inherited: true, updated_at: at },
  ] } } });
  render(<CiEntriesPanel base="/repos/d/a" kind="secrets" ownerSettingsHref="/acme/-/settings/secrets" />);
  expect(await screen.findByText("TOKEN")).toBeInTheDocument();
  expect(screen.getByText("overrides owner")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Manage in Organization" })).toHaveAttribute("href", "/acme/-/settings/secrets");
  expect(screen.queryByRole("button", { name: "Update ORG_ONLY" })).toBeNull();
});

it("shows the empty state", async () => {
  mockFetch({ "GET /api/v1/user/secrets": { body: { secrets: [] } } });
  render(<CiEntriesPanel base="/user" kind="secrets" />);
  expect(await screen.findByText("No Secrets yet")).toBeInTheDocument();
});

it("shows variable values and deletes after confirmation", async () => {
  let rows = [{ name: "REGION", scope: "repo", value: "eu", updated_at: at }];
  const calls = mockFetch({
    "GET /api/v1/repos/d/a/variables": () => ({ body: { variables: rows } }),
    "DELETE /api/v1/repos/d/a/variables/REGION": () => { rows = []; return { status: 204 }; },
  });
  render(<CiEntriesPanel base="/repos/d/a" kind="variables" />);
  expect(await screen.findByText("eu")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Delete REGION" }));
  await userEvent.click(screen.getByRole("button", { name: "Delete variable" }));
  expect(await screen.findByText("No Variables yet")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/repos/d/a/variables/REGION")).toBe(true);
});

it("shows a refusal from the server", async () => {
  mockFetch({ "GET /api/v1/repos/d/a/secrets": { status: 403, body: { detail: "admin access is required" } } });
  render(<CiEntriesPanel base="/repos/d/a" kind="secrets" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("admin access is required");
});
