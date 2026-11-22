import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { DeployKeysPanel } from "./DeployKeysPanel";

const base = { fingerprint: "SHA256:abc", public_key: "", key_type: "ssh-ed25519", last_used_at: null, created_at: "2026-01-01T00:00:00Z" };

it("shows read-only and read/write deploy keys", async () => {
  mockFetch({ "GET /api/v1/repos/daniel/atlas/deploy_keys": { body: { keys: [{ ...base, id: "1", title: "ci", read_only: true }, { ...base, id: "2", title: "deployer", read_only: false }] } } });
  render(<DeployKeysPanel owner="daniel" repo="atlas" />);
  expect(await screen.findByText("ci")).toBeInTheDocument();
  expect(screen.getByText("read-only")).toBeInTheDocument();
  expect(screen.getByText("read/write")).toBeInTheDocument();
});

it("removes a deploy key after confirmation", async () => {
  let keys = [{ ...base, id: "1", title: "ci", read_only: true }];
  const calls = mockFetch({
    "GET /api/v1/repos/daniel/atlas/deploy_keys": () => ({ body: { keys } }),
    "DELETE /api/v1/repos/daniel/atlas/deploy_keys/1": () => { keys = []; return { status: 204 }; },
  });
  render(<DeployKeysPanel owner="daniel" repo="atlas" />);
  await userEvent.click(await screen.findByRole("button", { name: "Remove ci" }));
  await userEvent.click(screen.getByRole("button", { name: "Remove key" }));
  expect(await screen.findByText("No deploy keys")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/repos/daniel/atlas/deploy_keys/1")).toBe(true);
});

it("surfaces the server's refusal", async () => {
  mockFetch({ "GET /api/v1/repos/daniel/atlas/deploy_keys": { status: 403, body: { rule: "repo.admin_required", detail: "you need admin rights on this Repository" } } });
  render(<DeployKeysPanel owner="daniel" repo="atlas" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("admin rights");
});
