import { render, screen } from "@testing-library/react";
import { typeInEditor } from "../test-utils/cmReady";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { SshKeysPanel } from "./SshKeysPanel";

const key = { id: "1", title: "laptop", fingerprint: "SHA256:abc", public_key: "ssh-ed25519 AAAA", key_type: "ssh-ed25519", read_only: false, last_used_at: null, created_at: "2026-01-01T00:00:00Z" };

it("lists keys with fingerprints and removes one after confirmation", async () => {
  let list = [key];
  const calls = mockFetch({
    "GET /api/v1/user/keys": () => ({ body: { keys: list } }),
    "DELETE /api/v1/user/keys/1": () => { list = []; return { status: 204 }; },
  });
  render(<SshKeysPanel />);
  expect(await screen.findByText("laptop")).toBeInTheDocument();
  expect(screen.getByText("SHA256:abc")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Remove laptop" }));
  await userEvent.click(screen.getByRole("button", { name: "Remove key" }));
  expect(await screen.findByText("No SSH keys yet")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/user/keys/1")).toBe(true);
});

it("adds a key and reloads the list", async () => {
  let list: typeof key[] = [];
  const calls = mockFetch({
    "GET /api/v1/user/keys": () => ({ body: { keys: list } }),
    "POST /api/v1/user/keys": () => { list = [key]; return { status: 201, body: { key } }; },
  });
  render(<SshKeysPanel />);
  await userEvent.click(await screen.findByRole("button", { name: "Add SSH key" }));
  await typeInEditor("Key", "ssh-ed25519 AAAA");
  await userEvent.click(screen.getAllByRole("button", { name: "Add SSH key" }).at(-1)!);
  expect(await screen.findByText("SHA256:abc")).toBeInTheDocument();
  expect(JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/user/keys")!.init?.body))).toEqual({ title: "", key: "ssh-ed25519 AAAA" });
});

it("shows a load error", async () => {
  mockFetch({ "GET /api/v1/user/keys": { status: 401, body: { rule: "auth.required", detail: "sign in" } } });
  render(<SshKeysPanel />);
  expect(await screen.findByRole("alert")).toBeInTheDocument();
});
