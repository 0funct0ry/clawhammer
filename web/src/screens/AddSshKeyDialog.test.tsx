import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { AddSshKeyDialog } from "./AddSshKeyDialog";

it("posts the key and hands back the stored key", async () => {
  const calls = mockFetch({ "POST /api/v1/user/keys": { status: 201, body: { key: { id: "1", title: "laptop" } } } });
  const onAdded = vi.fn();
  render(<AddSshKeyDialog open path="/user/keys" onClose={() => {}} onAdded={onAdded} />);
  expect(screen.getByRole("button", { name: "Add SSH key" })).toBeDisabled();
  expect(screen.queryByLabelText("Allow write access")).toBeNull();
  await userEvent.type(screen.getByLabelText("Title"), "laptop");
  await userEvent.type(screen.getByLabelText("Key"), "ssh-ed25519 AAAA");
  await userEvent.click(screen.getByRole("button", { name: "Add SSH key" }));
  expect(onAdded).toHaveBeenCalledWith({ id: "1", title: "laptop" });
  expect(JSON.parse(String(calls[0].init?.body))).toEqual({ title: "laptop", key: "ssh-ed25519 AAAA" });
});

it("deploy keys are read-only unless write access is ticked", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/d/a/deploy_keys": { status: 201, body: { key: { id: "2" } } } });
  render(<AddSshKeyDialog open deploy path="/repos/d/a/deploy_keys" onClose={() => {}} onAdded={() => {}} />);
  await userEvent.type(screen.getByLabelText("Key"), "ssh-ed25519 AAAA");
  await userEvent.click(screen.getByRole("button", { name: "Add deploy key" }));
  expect(JSON.parse(String(calls[0].init?.body)).read_only).toBe(true);
  await userEvent.type(screen.getByLabelText("Key"), "ssh-ed25519 BBBB");
  await userEvent.click(screen.getByLabelText("Allow write access"));
  await userEvent.click(screen.getByRole("button", { name: "Add deploy key" }));
  expect(JSON.parse(String(calls[1].init?.body)).read_only).toBe(false);
});

it("shows the server's error", async () => {
  mockFetch({ "POST /api/v1/user/keys": { status: 422, body: { rule: "ssh_key.invalid", detail: "RSA keys must be at least 3072 bits" } } });
  render(<AddSshKeyDialog open path="/user/keys" onClose={() => {}} onAdded={() => {}} />);
  await userEvent.type(screen.getByLabelText("Key"), "ssh-rsa AAAA");
  await userEvent.click(screen.getByRole("button", { name: "Add SSH key" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("3072 bits");
});
