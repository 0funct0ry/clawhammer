import { render, screen } from "@testing-library/react";
import { typeInEditor } from "../test-utils/cmReady";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AddGpgKeyDialog } from "./AddGpgKeyDialog";

it("posts the key and reports success", async () => {
  const calls = mockFetch({ "POST /api/v1/user/gpg_keys": { status: 201, body: {} } });
  const onAdded = vi.fn();
  render(<AddGpgKeyDialog open onClose={() => {}} onAdded={onAdded} />);
  await typeInEditor("Public key", "-----BEGIN PGP PUBLIC KEY BLOCK-----");
  await userEvent.click(screen.getByRole("button", { name: "Add GPG key" }));
  expect(onAdded).toHaveBeenCalled();
  expect(calls.some((c) => c.key === "POST /api/v1/user/gpg_keys")).toBe(true);
});

it("shows the server's error", async () => {
  mockFetch({ "POST /api/v1/user/gpg_keys": { status: 422, body: { rule: "gpg_key.invalid", detail: "that is not a valid armored OpenPGP public key" } } });
  render(<AddGpgKeyDialog open onClose={() => {}} onAdded={() => {}} />);
  await typeInEditor("Public key", "x");
  await userEvent.click(screen.getByRole("button", { name: "Add GPG key" }));
  expect(await screen.findByText(/not a valid armored/)).toBeInTheDocument();
});
