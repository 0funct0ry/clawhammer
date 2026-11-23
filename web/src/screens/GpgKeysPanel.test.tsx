import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { GpgKeysPanel } from "./GpgKeysPanel";

it("lists keys and removes one", async () => {
  let keys = [{ id: "1", key_id: "ABCDEF0123456789", emails: ["d@x.io"], created_at: "2026-01-01T00:00:00Z" }];
  mockFetch({
    "GET /api/v1/user/gpg_keys": () => ({ body: { keys } }),
    "DELETE /api/v1/user/gpg_keys/1": () => { keys = []; return { status: 204 }; },
  });
  render(<GpgKeysPanel />);
  expect(await screen.findByText("ABCDEF0123456789")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Remove ABCDEF0123456789" }));
  expect(await screen.findByText("No GPG keys yet")).toBeInTheDocument();
});
