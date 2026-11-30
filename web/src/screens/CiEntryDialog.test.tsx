import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { CiEntryDialog } from "./CiEntryDialog";

it("creates a secret, upper-casing the name, and never prefills the value when updating", async () => {
  const calls = mockFetch({ "PUT /api/v1/repos/d/a/secrets/MY_TOKEN": { status: 204 } });
  const onSaved = vi.fn(), onClose = vi.fn();
  render(<CiEntryDialog open base="/repos/d/a" kind="secrets" onClose={onClose} onSaved={onSaved} />);
  await userEvent.type(screen.getByLabelText("Name"), "my_token");
  await userEvent.type(screen.getByLabelText("Value"), "s3cret-value");
  await userEvent.click(screen.getByRole("button", { name: "Add secret" }));
  expect(JSON.parse(String(calls[0]!.init!.body))).toEqual({ value: "s3cret-value" });
  expect(onSaved).toHaveBeenCalled();
  expect(onClose).toHaveBeenCalled();
});

it("shows a hidden placeholder and a fixed name when updating a secret", () => {
  mockFetch({});
  render(<CiEntryDialog open base="/user" kind="secrets" name="TOKEN" onClose={() => {}} onSaved={() => {}} />);
  expect(screen.getByLabelText("Name")).toBeDisabled();
  expect(screen.getByLabelText("Value")).toHaveValue("");
  expect(screen.getByPlaceholderText("••••• (hidden)")).toBeInTheDocument();
});

it("warns when the secret is too short to mask and stays open", async () => {
  mockFetch({ "PUT /api/v1/user/secrets/TINY": { body: { warnings: ["too_short_to_mask"] } } });
  const onClose = vi.fn();
  render(<CiEntryDialog open base="/user" kind="secrets" onClose={onClose} onSaved={() => {}} />);
  await userEvent.type(screen.getByLabelText("Name"), "tiny");
  await userEvent.type(screen.getByLabelText("Value"), "ab");
  await userEvent.click(screen.getByRole("button", { name: "Add secret" }));
  expect(await screen.findByText(/too short to mask/)).toBeInTheDocument();
  expect(onClose).not.toHaveBeenCalled();
});

it("shows the server error", async () => {
  mockFetch({ "PUT /api/v1/user/variables/BAD": { status: 422, body: { detail: "name must match" } } });
  render(<CiEntryDialog open base="/user" kind="variables" onClose={() => {}} onSaved={() => {}} />);
  await userEvent.type(screen.getByLabelText("Name"), "bad");
  await userEvent.type(screen.getByLabelText("Value"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Add variable" }));
  expect(await screen.findByText("name must match")).toBeInTheDocument();
});
